<?php

// Usage: php scripts/export-php.php /path/to/holidays metadata|parity|lunar|taiwan|nepal|translations

use Carbon\CarbonImmutable;
use Spatie\Holidays\Contracts\HasRegions;
use Spatie\Holidays\Countries\Taiwan;
use Spatie\Holidays\CountryRegistry;
use Spatie\Holidays\Holidays;

$source = $argv[1];
require $source.'/vendor/autoload.php';
date_default_timezone_set('UTC');
CarbonImmutable::setTestNow('2024-01-01 00:00:00 UTC');
$mode = $argv[2];

if ($mode === 'taiwan') {
    $calendar = new ReflectionClass(Taiwan::class)->getConstant('OFFICIAL_CALENDAR');
    echo json_encode($calendar, JSON_UNESCAPED_UNICODE | JSON_UNESCAPED_SLASHES | JSON_THROW_ON_ERROR)."\n";
    exit;
}

if ($mode === 'nepal') {
    $calendar = [];
    foreach ([2024, 2025] as $year) {
        $calendar[$year] = Holidays::for('np', $year)->get();
    }
    echo json_encode($calendar, JSON_PRETTY_PRINT | JSON_UNESCAPED_UNICODE | JSON_UNESCAPED_SLASHES | JSON_THROW_ON_ERROR)."\n";
    exit;
}

if ($mode === 'translations') {
    $translations = [];
    foreach (glob($source.'/lang/*/*/holidays.json') as $file) {
        $country = basename(dirname($file, 2));
        $locale = basename(dirname($file));
        $translations[$country][$locale] = json_decode(file_get_contents($file), true, flags: JSON_THROW_ON_ERROR);
    }
    echo json_encode($translations, JSON_PRETTY_PRINT | JSON_UNESCAPED_UNICODE | JSON_UNESCAPED_SLASHES | JSON_THROW_ON_ERROR)."\n";
    exit;
}

if ($mode === 'lunar') {
    foreach (['chinese', 'dangi'] as $system) {
        $formatter = new IntlDateFormatter(
            $system === 'dangi' ? 'ko-KR@calendar=dangi' : 'zh-CN@calendar=chinese',
            IntlDateFormatter::SHORT,
            IntlDateFormatter::NONE,
            $system === 'dangi' ? 'Asia/Seoul' : 'Asia/Shanghai',
            IntlDateFormatter::TRADITIONAL,
            'r-M-d',
        );
        $timezone = new DateTimeZone($system === 'dangi' ? 'Asia/Seoul' : 'Asia/Shanghai');
        for ($year = 1; $year <= 9999; $year++) {
            for ($month = 1; $month <= 12; $month++) {
                $timestamp = $formatter->parse("{$year}-{$month}-1");
                if ($timestamp === false) {
                    throw new RuntimeException("Cannot calculate {$system} {$year}-{$month}");
                }
                $date = (new DateTimeImmutable('@'.$timestamp))->setTimezone($timezone);
                $day = (int) (new DateTimeImmutable($date->format('Y-m-d'), new DateTimeZone('UTC')))
                    ->diff(new DateTimeImmutable(sprintf('%04d-01-01', $year), new DateTimeZone('UTC')))->days;
                echo pack('v', $day);
            }
        }
    }
    exit;
}

$metadata = [];
foreach (CountryRegistry::all() as $code => $class) {
    $country = $class::make();
    $reflection = new ReflectionClass($country);
    $regions = is_a($class, HasRegions::class, true) ? $class::regions() : [];
    $metadata[$code] = [
        'class' => $reflection->getShortName(),
        'locale' => $reflection->getMethod('defaultLocale')->invoke($country),
        'range' => $reflection->getMethod('supportedYearRange')->invoke($country),
        'regions' => $regions,
    ];
}

if ($mode === 'metadata') {
    echo json_encode($metadata, JSON_PRETTY_PRINT | JSON_UNESCAPED_UNICODE | JSON_THROW_ON_ERROR);
    exit;
}

if ($mode !== 'parity') {
    throw new InvalidArgumentException("Unknown mode: {$mode}");
}

$years = range(1901, 2100);
$rows = [];
foreach ($metadata as $code => $configuration) {
    $locales = [null, 'unknown'];
    $country = CountryRegistry::find($code)::make();
    foreach (glob($source.'/lang/'.$country->countryCode().'/*/holidays.json') as $file) {
        $locales[] = basename(dirname($file));
    }
    foreach ([null, ...$configuration['regions']] as $region) {
        foreach ($locales as $locale) {
            $hash = hash_init('sha256');
            $successfulYears = 0;
            foreach ($years as $year) {
                try {
                    $holidays = Holidays::for($code, $year, $locale, $region)->get();
                    $values = array_map(static fn ($holiday) => [
                        'date' => $holiday->date->toDateString(),
                        'name' => $holiday->name,
                        'region' => $holiday->region,
                        'type' => $holiday->type->value,
                    ], $holidays);
                    usort($values, static fn ($a, $b) => [$a['date'], $a['name'], $a['type'], $a['region'] ?? ''] <=> [$b['date'], $b['name'], $b['type'], $b['region'] ?? '']);
                    $encoded = json_encode($values, JSON_UNESCAPED_UNICODE | JSON_UNESCAPED_SLASHES | JSON_UNESCAPED_LINE_TERMINATORS | JSON_THROW_ON_ERROR);
                    $successfulYears++;
                } catch (Throwable $exception) {
                    $encoded = 'error';
                }
                hash_update($hash, $encoded."\n");
            }
            $rows[] = ['country' => $code, 'region' => $region, 'locale' => $locale, 'successful_years' => $successfulYears, 'sha256' => hash_final($hash)];
        }
    }
    fwrite(STDERR, $code."\n");
}

echo json_encode([
    'reference' => trim(shell_exec('git -C '.escapeshellarg($source).' rev-parse HEAD')),
    'icu' => INTL_ICU_VERSION,
    'years' => $years,
    'rows' => $rows,
], JSON_PRETTY_PRINT | JSON_UNESCAPED_SLASHES | JSON_THROW_ON_ERROR)."\n";

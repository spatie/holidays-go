package holidays

import (
	"fmt"
)

type myanmarRules struct{ ruleContext }

func (c myanmarRules) allHolidays(year int) []Holiday {

	return []Holiday{makeHoliday("လွတ်လပ်ရေးနေ့", parseRuleDate(fmt.Sprint(year, "-01-04")), National, ""),
		makeHoliday("ကရင်နှစ်သစ်ကူးနေ့", parseRuleDate(fmt.Sprint(year, "-01-11")), National, ""),
		makeHoliday("ပြည်ထောင်စုနေ့", parseRuleDate(fmt.Sprint(year, "-02-12")), National, ""),
		makeHoliday("တောင်သူလယ်သမားနေ့", parseRuleDate(fmt.Sprint(year, "-03-02")), National, ""),
		makeHoliday("တပေါင်းလပြည့်နေ့", parseRuleDate(fmt.Sprint(year, "-03-24")), National, ""),
		makeHoliday("တပ်မတော်နေ့", parseRuleDate(fmt.Sprint(year, "-03-27")), National, ""),
		makeHoliday("မြန်မာနှစ်သစ်ကူးရုံးပိတ်ရက် ၁", parseRuleDate(fmt.Sprint(year, "-04-13")), National, ""),
		makeHoliday("မြန်မာနှစ်သစ်ကူးရုံးပိတ်ရက် ၂", parseRuleDate(fmt.Sprint(year, "-04-14")), National, ""),
		makeHoliday("မြန်မာနှစ်သစ်ကူးရုံးပိတ်ရက် ၃", parseRuleDate(fmt.Sprint(year, "-04-15")), National, ""),
		makeHoliday("မြန်မာနှစ်သစ်ကူးရုံးပိတ်ရက် ၄", parseRuleDate(fmt.Sprint(year, "-04-16")), National, ""),
		makeHoliday("မြန်မာနှစ်သစ်ကူးရုံးပိတ်ရက် ၅", parseRuleDate(fmt.Sprint(year, "-04-17")), National, ""),
		makeHoliday("မြန်မာနှစ်သစ်ကူးရုံးပိတ်ရက် ၆", parseRuleDate(fmt.Sprint(year, "-04-18")), National, ""),
		makeHoliday("မြန်မာနှစ်သစ်ကူးရုံးပိတ်ရက် ၇", parseRuleDate(fmt.Sprint(year, "-04-19")), National, ""),
		makeHoliday("မြန်မာနှစ်သစ်ကူးရုံးပိတ်ရက် ၈", parseRuleDate(fmt.Sprint(year, "-04-20")), National, ""),
		makeHoliday("မြန်မာနှစ်သစ်ကူးရုံးပိတ်ရက် ၉", parseRuleDate(fmt.Sprint(year, "-04-21")), National, ""),
		makeHoliday("အလုပ်သမားနေ့", parseRuleDate(fmt.Sprint(year, "-05-01")), National, ""),
		makeHoliday("ကဆုန်လပြည့်နေ့", parseRuleDate(fmt.Sprint(year, "-05-22")), National, ""),
		makeHoliday("အာဇာနည်နေ့", parseRuleDate(fmt.Sprint(year, "-07-19")), National, ""),
		makeHoliday("ဝါဆိုလပြည့်နေ့", parseRuleDate(fmt.Sprint(year, "-07-20")), National, ""),
		makeHoliday("သီတင်းကျွတ်ရုံးပိတ်ရက် ၁", parseRuleDate(fmt.Sprint(year, "-10-16")), National, ""),
		makeHoliday("သီတင်းကျွတ်ရုံးပိတ်ရက် ၂", parseRuleDate(fmt.Sprint(year, "-10-17")), National, ""),
		makeHoliday("သီတင်းကျွတ်ရုံးပိတ်ရက် ၃", parseRuleDate(fmt.Sprint(year, "-10-18")), National, ""),
		makeHoliday("တန်ဆောင်မုန်းလပြည့်နေ့", parseRuleDate(fmt.Sprint(year, "-11-15")), National, ""),
		makeHoliday("အမျိုးသားအောင်ပွဲနေ့", parseRuleDate(fmt.Sprint(year, "-11-25")), National, ""),
		makeHoliday("ခရစ်စမတ်နေ့", parseRuleDate(fmt.Sprint(year, "-12-25")), National, "")}
}

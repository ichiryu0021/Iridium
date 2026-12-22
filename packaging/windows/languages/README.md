# Inno Setup language files

`ChineseSimplified.isl` and `ChineseTraditional.isl` come from the Inno Setup repository at tag
`is-6_7_3` (`Files/Languages/Unofficial`), fetched from:

- https://github.com/jrsoftware/issrc/blob/is-6_7_3/Files/Languages/Unofficial/ChineseSimplified.isl
- https://github.com/jrsoftware/issrc/blob/is-6_7_3/Files/Languages/Unofficial/ChineseTraditional.isl

Their headers keep the translators' attribution. The Traditional file is based on an older
Inno Setup message set; this copy removes three obsolete message names and adds Traditional
Chinese translations for the 23 messages introduced by newer Inno Setup versions, so the
compiler emits no fallback-to-English warnings.

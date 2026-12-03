# SubFix — مصلح الترجمة العربي / Arabic Subtitle Fixer

بيصلّح ملفات الترجمة العربية اللي بتظهر رموز غريبة (????) أو حروف بايظة بسبب الترميز، وبيحوّلها لـ UTF-8.
الصيغ المدعومة: srt, ass, ssa, vtt, sub, smi, txt, lrc

SubFix fixes Arabic subtitle files that show garbled text or ???? because of a wrong encoding, and converts them to UTF-8.
Supported formats: srt, ass, ssa, vtt, sub, smi, txt, lrc

من v5 تقدر تختار أو تسحب كذا ملف مرة واحدة وتحوّلهم كلهم، ومن v5.1 البرنامج مابيكتبش فوق أي ملف موجود (بيضيف رقم للاسم).

Since v5 you can select or drag several files and convert them all at once. Since v5.1 it never overwrites an existing file (it adds a number to the name).

## التحميل / Download
من صفحة Releases نزّل `SubFix.zip`، فك الضغط وشغّل `SubFix.exe` (من غير تثبيت).

Grab `SubFix.zip` from the Releases page, unzip it, and run `SubFix.exe` (no install).

## الأمان / Security
- البرنامج **غير موقّع رقميا**، فممكن Windows SmartScreen أو برنامج الحماية يطلع تحذير غلط (false alarm). ده شائع في البرامج الصغيرة غير الموقّعة.
- **مفيش ضمان إن البرنامج آمن.** لو مش واثق، ابنيه من الكود المصدري بنفسك (شوف `BUILD.txt`) أو متستخدمهوش.
- بعد فك الضغط، قارن SHA-256 بتاع `SubFix.exe` بالقيمة دي:
  `fcf679bd33a0c3e410dde16878d35afce2bcc3271015599b8454a49b8a829d76`

- The exe is **unsigned**, so Windows SmartScreen or your antivirus may show a false alarm. This is common for small unsigned programs.
- **There is no guarantee that it is safe.** If you are unsure, build it from source yourself (see `BUILD.txt`) or do not use it.
- After unzipping, compare the SHA-256 of `SubFix.exe` with:
  `fcf679bd33a0c3e410dde16878d35afce2bcc3271015599b8454a49b8a829d76`

![Kaspersky Threat Intelligence Portal hash lookup for SubFix.exe v5.1](docs/kaspersky-v5.1.jpg)

نتيجة بحث عن الـ SHA-256 بتاع `SubFix.exe` v5.1 في بوابة Kaspersky Threat Intelligence يوم 4 ديسمبر 2026. دي نتيجة بحث عن الهاش وقت اللقطة بس، مش ضمان إن البرنامج آمن. تقدر تعمل البحث بنفسك: https://opentip.kaspersky.com/

Result of a SHA-256 hash lookup for `SubFix.exe` v5.1 on the Kaspersky Threat Intelligence Portal, taken on December 4, 2026. It reflects that lookup at that time only and is not a guarantee that the program is safe. You can repeat the lookup yourself: https://opentip.kaspersky.com/

## البناء / Build
شوف `BUILD.txt`. بلغة Go، والاختبارات `go test ./...`

See `BUILD.txt`. Built with Go; tests: `go test ./...`

---
id: clf-l-4.3
exam: clf-c02
lang: ar
title: "الموارد التقنية وخطط AWS Support"
summary: "خطط AWS Support الحالية، وTrusted Advisor وAWS Health، والشركاء وAWS Marketplace، وأين تجد الوثائق وإجابات المجتمع، وكيفية الإبلاغ عن إساءة الاستخدام."
---

## السيناريو

تدير سلسلة متاجر تجزئة نظام الدفع الخاص بها على AWS. في الشهر الماضي اضطرت مشكلة في قاعدة البيانات عند الساعة 3 صباحًا إلى الانتظار حتى الصباح، لأن الشركة كانت تملك Basic Support فقط ولم يكن بالإمكان الوصول إلى أي شخص في AWS لحالة تقنية. خسرت المتاجر أربع ساعات من مدفوعات البطاقات. يريد المدير التقني الآن مساعدة تقنية على مدار الساعة للإنتاج، وجهة اتصال مسماة في AWS لمراجعات البنية قبل موسم الأعياد، وطريقة لرؤية الحوادث من جانب AWS التي تؤثر على موارد الشركة، وقائمة بالأماكن التي يجب أن يبحث فيها المهندسون قبل فتح تذكرة دعم. يتولى مدير السحابة التذكرة.

## ما تحتاج إلى معرفته

### خطط AWS Support (التشكيلة الحالية)

| الخطة | الميزات الرئيسية |
|---|---|
| **Basic** | مضمنة لكل حساب. مساعدة الحساب والفوترة، وزيادات حصص الخدمة (service quota increases)، والوثائق، والأوراق البيضاء، وAWS re:Post، وفحوصات Trusted Advisor الأساسية، وAWS Health Dashboard |
| **AWS Business Support+** | دعم تقني على مدار 24x7 مع مساعدة مدعومة بالذكاء الاصطناعي تعرف بيئتك، وإمكانية الوصول إلى مهندسي AWS. وفحوصات Trusted Advisor الكاملة |
| **AWS Enterprise Support** | كل ما سبق بالإضافة إلى **technical account manager (TAM)** مخصص، واستجابة أسرع للحالات الحرجة للأعمال، وتضمين AWS Security Incident Response |
| **AWS Unified Operations** | أعلى مستوى، للعمليات بالغة الأهمية مع أوثق مستوى من المشاركة |

أعلنت AWS أن الخطط الأقدم **Developer** و**Business** و**Enterprise On-Ramp** تنتهي في 1 يناير 2027. والمواد الدراسية الأقدم التي تدرج تلك الخطط قديمة بالنسبة للعملاء الجدد.

### اختيار خطة

| الحاجة | أقل خطة مناسبة |
|---|---|
| أسئلة الفوترة وزيادات الحصص فقط | Basic |
| حالات تقنية على مدار 24x7 للإنتاج | Business Support+ |
| TAM مخصص ومراجعات استباقية | Enterprise Support |
| عمليات بالغة الأهمية مع أوثق مشاركة | Unified Operations |

### AWS Trusted Advisor

يفحص **AWS Trusted Advisor** بيئة AWS الخاصة بك ويقدم توصيات عندما تكون هناك فرص لتوفير المال، أو تحسين توافر النظام وأدائه، أو المساعدة في سد الثغرات الأمنية. وتشمل الفئات تحسين التكلفة، والأداء، والأمان، والتسامح مع الأعطال، وحدود الخدمة (الحصص)، والتميز التشغيلي. تتضمن خطة Basic مجموعة أساسية من الفحوصات؛ وتحصل خطة Business Support+ وما فوق على جميع الفحوصات ويمكنها استخدامها عبر AWS Support API.

### AWS Health

يمنح **AWS Health** رؤية مستمرة لحالة مواردك وخدمات AWS التي تستخدمها. وتعرض **AWS Health Dashboard** الأحداث التي تؤثر على حسابك، مثل انقطاع في AZ واحدة أو صيانة مجدولة أو إجراء مطلوب، إضافة إلى الحالة العامة للخدمة. وتتيح لك **AWS Health API** أتمتة الاستجابات، مثل إرسال الأحداث إلى Amazon EventBridge ومن ثم إلى قناة محادثة.

### العثور على إجابات قبل فتح تذكرة دعم

| المورد | ما يقدمه |
|---|---|
| **AWS documentation** و**whitepapers** | المرجع الرسمي لكل خدمة، وإرشادات البنية المعمارية |
| **AWS Prescriptive Guidance** | استراتيجيات وأدلة وأنماط مجربة للترحيل والبنى المعمارية |
| **AWS Knowledge Center** | إجابات عن أسئلة الدعم الأكثر شيوعًا |
| **AWS re:Post** | أسئلة وإجابات المجتمع، بمشاركة خبراء AWS |
| **AWS blogs** و**AWS Skill Builder** | الأخبار والأمثلة والتدريب |

### الشركاء وMarketplace

- تشمل **AWS Partner Network (APN)** **system integrators**، وهم شركاء استشاريون يصممون أحمال العمل ويرحلونها ويشغلونها، و**independent software vendors (ISVs)**، الذين يبيعون برامج تعمل على AWS أو تتكامل معها. ويحصل الشركاء على التدريب والشهادات ومزايا أخرى.
- **AWS Marketplace** هو كتالوج رقمي منسق لبرامج وبيانات وخدمات الطرف الثالث يمكنك العثور عليها وشراؤها ونشرها وإدارتها على AWS. تظهر الرسوم على فاتورة AWS الخاصة بك، ويوفر أدوات لإدارة التكاليف والحوكمة والاستحقاقات.
- **AWS Professional Services** و**AWS solutions architects** هم خبراء AWS أنفسهم للمشاريع الأكبر وإرشادات التصميم.

### الإبلاغ عن إساءة الاستخدام

إذا استُخدمت موارد AWS لإساءة الاستخدام، مثل الرسائل المزعجة (spam) أو فحص المنافذ (port scanning) أو هجمات حجب الخدمة (denial of service) أو المحتوى غير القانوني، فإنك تبلغ عنها إلى **AWS Trust and Safety team**، سواء كانت الموارد لك أم لعميل آخر.

## كيف يعمل ذلك عمليا

يكتب مدير السحابة قرار الدعم.

```text
Requirement                              Answer
24x7 technical help for checkout         AWS Business Support+ (minimum)
Named contact for architecture reviews   AWS Enterprise Support (TAM)
AWS-side incidents for our resources     AWS Health Dashboard, events to EventBridge
Health checks on cost, security, limits  Trusted Advisor, full checks with paid plan
Decision: Enterprise Support on the production account
```

### فتح تذكرة عند الساعة 3 صباحًا

مع الخطة الجديدة، يفتح المهندس المناوب **Support Center**، ويختار الدعم التقني، والخدمة (Amazon RDS)، ومستوى الخطورة الذي يطابق تأثير الإنتاج. كما يمكن فتح التذكرة من CLI:

```text
aws support create-case --subject "RDS checkout DB unreachable" --service-code amazon-rds --severity-code urgent --category-code connectivity --communication-body "Production checkout database not accepting connections since 03:05 UTC."
```

تتطلب AWS Support API المستخدمة في هذا الأمر خطة دعم مدفوعة.

### توجيه أحداث AWS Health

ينشئ الفريق قاعدة EventBridge تطابق أحداث AWS Health لـ RDS وEC2 وترسلها إلى موضوع SNS لقناة المناوبة. وعندما تجدول AWS صيانة على مضيف قاعدة بيانات، يراها الفريق قبل أيام بدلًا من رؤيتها أثناء الحادثة.

### قائمة المحطة الأولى للمهندسين

قبل فتح تذكرة، يتحقق المهندسون من AWS Health Dashboard بحثًا عن حدث من جانب AWS، ثم من Knowledge Center ووثائق AWS لرسالة الخطأ، ثم من re:Post. ويتم حجز مراجعة البنية لموسم الأعياد مع TAM، الذي يرتب أيضًا مراجعة لنتائج Trusted Advisor.

## الأخطاء الشائعة

- **توقع فتح حالات تقنية على خطة Basic.** تغطي Basic مساعدة الحساب والفوترة؛ ويتطلب الدعم التقني خطة مدفوعة.
- **توقع وجود TAM في Business Support+.** يأتي TAM المخصص مع Enterprise Support وما فوق.
- **استخدام أسماء الخطط القديمة.** خطط Developer وBusiness وEnterprise On-Ramp في طريقها للانتهاء؛ تعلّم التشكيلة الحالية.
- **الخلط بين Trusted Advisor وAWS Health.** يفحص Trusted Advisor تكوينك؛ بينما يبلغ AWS Health عن أحداث AWS التي تؤثر عليك.
- **الإبلاغ عن إساءة الاستخدام عبر تذكرة دعم فقط.** تذهب بلاغات إساءة الاستخدام إلى AWS Trust and Safety team.

## تركيز الاختبار

- مقارنة خطط AWS Support الحالية واختيار أقل خطة تلبي الحاجة.
- معرفة ما يفحصه Trusted Advisor وأي الخطط تحصل على المجموعة الكاملة.
- التعرف على AWS Health Dashboard وAWS Health API للأحداث التي تؤثر على مواردك.
- تحديد الوثائق وPrescriptive Guidance وKnowledge Center وre:Post كموارد للمساعدة الذاتية.
- شرح أدوار APN وsystem integrators وISVs وAWS Marketplace وTrust and Safety team.

## الملخص

- الخطط الحالية: Basic وBusiness Support+ وEnterprise Support وUnified Operations.
- تضيف Business Support+ مساعدة تقنية على مدار 24x7؛ وتضيف Enterprise Support مدير حساب تقنيًا مخصصًا (TAM).
- يوصي Trusted Advisor بتغييرات للتكلفة والأداء والأمان والتسامح مع الأعطال والحدود.
- يعرض AWS Health أحداث AWS التي تؤثر على حسابك ويمكنه تغذية الأتمتة.
- يكمل الشركاء وMarketplace والوثائق وre:Post وTrust and Safety team مجموعة الموارد.

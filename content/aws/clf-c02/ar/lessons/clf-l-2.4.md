---
id: clf-l-2.4
exam: clf-c02
exam_version: "exam guide revision 1.3 (2026-10-29), latest on the revisions page"
objective_ids: [clf-2.4]
lang: ar
title: "خدمات الأمان: Shield وWAF وGuardDuty وInspector وSecurity Hub ومصادر المساعدة"
summary: "أي خدمة AWS تصد الهجمات، وأيها تكشف التهديدات، وأيها تعثر على الثغرات أو البيانات الحساسة، وكيف تتكامل ضوابط الشبكة، وأين توجد النصائح والمنتجات الأمنية."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/waf/latest/developerguide/shield-chapter.html
    title: "AWS Shield (AWS documentation)"
    checked: 2026-11-24
    expect: ["DDoS"]
  - url: https://docs.aws.amazon.com/waf/latest/developerguide/waf-chapter.html
    title: "AWS WAF (AWS documentation)"
    checked: 2026-11-24
    expect: ["web application firewall"]
  - url: https://docs.aws.amazon.com/guardduty/latest/ug/what-is-guardduty.html
    title: "What is Amazon GuardDuty? (AWS documentation)"
    checked: 2026-11-24
    expect: ["threat detection"]
  - url: https://docs.aws.amazon.com/inspector/latest/user/what-is-inspector.html
    title: "What is Amazon Inspector? (AWS documentation)"
    checked: 2026-11-24
    expect: ["vulnerability", "Amazon EC2 instances", "container images in Amazon ECR", "Lambda functions"]
  - url: https://docs.aws.amazon.com/securityhub/latest/userguide/what-is-securityhub.html
    title: "What is AWS Security Hub? (AWS documentation)"
    checked: 2026-11-24
    expect: ["security posture"]
  - url: https://docs.aws.amazon.com/awssupport/latest/user/trusted-advisor.html
    title: "AWS Trusted Advisor (AWS Support User Guide)"
    checked: 2026-11-24
    expect: ["close security gaps"]
  - url: https://docs.aws.amazon.com/securityhub/latest/userguide/what-are-securityhub-services.html
    title: "What are Security Hub and Security Hub CSPM?"
    checked: 2026-12-24
    expect: ["Security Hub CSPM", "Security Hub", "GuardDuty", "Inspector"]
  - url: https://docs.aws.amazon.com/macie/latest/user/what-is-macie.html
    title: "What is Amazon Macie?"
    checked: 2026-12-24
    expect: ["sensitive data", "Amazon S3"]
  - url: https://docs.aws.amazon.com/aws-certification/latest/cloud-practitioner-02/clf-02-revisions.html
    title: "CLF-C02 exam guide revisions"
    checked: 2026-12-24
    expect: ["1.3", "October 29, 2026"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
:::brief خطة الاستجابة لأسبوع حوادث أمنية
يتعرض بائع تذاكر عبر الإنترنت لهجمات متتالية على مدار ثلاثة أيام: يوم الثلاثاء يشهد فيضان DDoS ضخماً أثناء بيع تذاكر حفل، ويوم الأربعاء تكشف السجلات عن بيانات اعتماد مسربة تُستخدم من عنوان IP خبيث، ويوم الخميس يظهر ثغرة CVE في مكتبة غير محدثة على خادمي ويب EC2. مطابقة كل تهديد مع **خدمة الحماية أو الكشف أو الفحص أو التجميع الدقيقة في AWS** تمنح فريق العمليات دفاعاً موحداً.
:::

## كيف تتدرج خدمات أمان AWS من حماية الحافة إلى الرؤية المركزية

```oca-walkthrough
{
  "id": "clf-l-2-4-security-pipeline",
  "mode": "flow",
  "platform": "AWS Layered Security Architecture",
  "title": "مطابقة هجمات DDoS وهجمات الويب والتهديدات النشطة وثغرات CVE مع خدمات أمان AWS المناسبة",
  "caption": "يمتص Shield فيضانات DDoS، ويصفّي WAF حركة HTTP الخبيثة، ويكشف GuardDuty التهديدات النشطة من السجلات، ويفحص Inspector ثغرات البرمجيات، ويجمّع Security Hub كل الملاحظات.",
  "trademark": "Original OpenCert Academy architectural diagram based on AWS documentation. Amazon Web Services and AWS are trademarks of Amazon.com, Inc. or its affiliates. OpenCert Academy is not affiliated with or endorsed by Amazon Web Services.",
  "nodes": [
    { "id": "sh", "role": "دفاع DDoS", "label": "AWS Shield" },
    { "id": "waf", "role": "مرشح HTTP طبقة L7", "label": "AWS WAF" },
    { "id": "gd", "role": "كشف التهديدات", "label": "Amazon GuardDuty" },
    { "id": "insp", "role": "فحص CVE", "label": "Amazon Inspector" },
    { "id": "hub", "role": "لوحة موحدة", "label": "AWS Security Hub" }
  ],
  "edges": [
    { "from": "sh", "to": "waf", "label": "حركة L3/L4 نظيفة" },
    { "from": "waf", "to": "gd", "label": "سجلات وقت التشغيل" },
    { "from": "gd", "to": "hub", "label": "ملاحظات التهديدات" },
    { "from": "insp", "to": "hub", "label": "ملاحظات CVE" }
  ],
  "steps": [
    {
      "label": "1. امتصاص فيضانات DDoS عند الحافة (AWS Shield)",
      "note": "خدمة Shield Standard تلقائية ومجانية لكل حسابات AWS (حماية L3/L4 على CloudFront وRoute 53). وتضيف Shield Advanced المدفوعة تخفيفاً محسناً والوصول إلى Shield Response Team (SRT) وحماية من تكاليف التوسع.",
      "activeNodes": ["sh"],
      "states": { "sh": "تم تخفيف DDoS" },
      "badge": "Shield يوقف الفيضانات؛ وWAF يفحص حمولات HTTP"
    },
    {
      "label": "2. تصفية طلبات HTTP الخبيثة والروبوتات (AWS WAF)",
      "note": "عند إرفاقها بـ CloudFront أو Application Load Balancers أو API Gateway، تحجب AWS WAF حقن SQL وXSS والروبوتات الضارة والمناطق المحظورة وعناوين IP ذات المعدل العالي.",
      "activeNodes": ["sh", "waf"],
      "activeEdge": "sh->waf",
      "states": { "waf": "قواعد SQLi ومعدل الطلبات" },
      "badge": "استخدم AWS Firewall Manager لفرض قواعد WAF وShield عبر Organizations"
    },
    {
      "label": "3. كشف الاختراقات النشطة من السجلات (Amazon GuardDuty)",
      "note": "يحلل GuardDuty سجلات CloudTrail وVPC Flow Logs وDNS باستخدام استخبارات التهديدات والتعلم الآلي دون وكلاء للإبلاغ عن المفاتيح المسروقة أو التعدين أو عناوين IP الخبيثة.",
      "activeNodes": ["gd"],
      "states": { "gd": "تم رصد مفتاح مسروق" },
      "badge": "خدمة إقليمية: فعّل GuardDuty في كل Region نشط"
    },
    {
      "label": "4. فحص EC2 وصور ECR وLambda بحثاً عن CVEs (Amazon Inspector)",
      "note": "يفحص Inspector مثيلات EC2 وصور حاويات ECR ودوال Lambda باستمرار للعثور على الثغرات المعروفة والتعرض الشبكي غير المقصود، ويعيد الفحص مع كل CVE جديد.",
      "activeNodes": ["insp"],
      "states": { "insp": "CVE في مكتبة قديمة" },
      "badge": "هل تحتاج اكتشاف بيانات PII الحساسة في S3؟ استخدم Amazon Macie"
    },
    {
      "label": "5. تجميع كل الملاحظات وتقييم الوضع الأمني (AWS Security Hub)",
      "note": "يجمع Security Hub الملاحظات من GuardDuty وInspector وMacie وأدوات الشركاء في لوحة متعددة الحسابات تُفحص مقابل معايير الأمان (بينما يحلل Amazon Detective السبب الجذري).",
      "activeNodes": ["gd", "insp", "hub"],
      "activeEdge": "insp->hub",
      "states": { "hub": "رؤية موحدة للوضع الأمني" },
      "badge": "يحوّل التنبيهات المتفرقة إلى قائمة إجراءات مرتبة"
    }
  ]
}
```

## مصفوفة مرجعية سريعة لخدمات الأمان والتوجيه في AWS

| الحاجة الأمنية | خدمة AWS الدقيقة | الكلمة المفتاحية المميزة في الامتحان |
|---|---|---|
| **حماية DDoS** | **AWS Shield** (**Standard** مجانية تلقائية؛ **Advanced** مدفوعة + SRT + حماية التكلفة) | فيضان DDoS، L3/L4، Shield Response Team |
| **تصفية طلبات الويب** | **AWS WAF** (على CloudFront وALB وAPI Gateway) | حقن SQL، XSS، حظر IP بالمعدل، التحكم بالروبوتات |
| **قواعد جدار حماية متعددة الحسابات** | **AWS Firewall Manager** | إدارة مركزية لـ WAF وShield Advanced وSecurity Groups عبر Organizations |
| **كشف التهديدات النشطة** | **Amazon GuardDuty** | تحليل CloudTrail وVPC Flow Logs وDNS بالذكاء الاصطناعي |
| **فحص ثغرات البرمجيات** | **Amazon Inspector** | فحص آلي للثغرات والتعرض الشبكي على **EC2 وECR وLambda** |
| **اكتشاف البيانات الحساسة في S3** | **Amazon Macie** | اكتشاف PII والبطاقات والحاويات المكشوفة في **Amazon S3** |
| **تحقيق السبب الجذري** | **Amazon Detective** | رسم بياني للنشاط لمعرفة *سبب* وقوع ملاحظة أمنية |
| **الملاحظات المركزية والوضع الأمني** | **AWS Security Hub** | تجميع ملاحظات GuardDuty وInspector وMacie وفحص المعايير |
| **جدران حماية المثيلات والشبكات الفرعية** | **Security Groups** (stateful، سماح فقط) و**Network ACLs** (stateless، سماح ورفض) | ضوابط شبكة VPC |
| **توجيهات التكوين وأدوات الشركاء** | **AWS Trusted Advisor** و**AWS Marketplace** و**AWS Knowledge Center / Docs** | إغلاق المنافذ المفتوحة وMFA الجذر وشراء أجهزة أمان الشركاء |

فعّل GuardDuty بسرعة في Region النشط:

```bash
aws guardduty create-detector --enable --region eu-west-1
```

:::predict توقع قبل التحقق: يريد مهندس (1) العثور تلقائياً على المكتبات القديمة المصابة بثغرات CVE على EC2 وصور ECR، و(2) اكتشاف حاويات Amazon S3 التي تضم أرقام هوية حساسة للعملاء. ما الخدمتان المختلفتان في AWS؟
**1. Amazon Inspector** لفحص EC2 وECR وLambda بحثاً عن ثغرات البرمجيات (CVEs) والتعرض الشبكي. **2. Amazon Macie** لاكتشاف البيانات الحساسة (PII) والحاويات العامة أو غير المشفرة في **Amazon S3**.
:::

:::warning خلط شائع في خدمات أمان AWS
- **اختيار WAF لهجمات DDoS الحجمية بدلاً من Shield**: **Shield** يصد فيضانات DDoS؛ بينما **WAF** يصفي محتوى طلبات HTTP/HTTPS.
- **الخلط بين GuardDuty وInspector**: يكشف **GuardDuty** *التهديدات النشطة* في السجلات، بينما يفحص **Inspector** *ثغرات البرمجيات (CVEs)*.
- **الظن بأن Shield Standard مدفوعة**: **Shield Standard** مجانية وتلقائية لكل حساب؛ و**Shield Advanced** هي الفئة المدفوعة.
:::

:::exam-lens نقاط مراجعة CLF-C02 Domain 2 (clf-2.4)
- طابق التهديدات بسرعة: DDoS -> **Shield**؛ SQLi/XSS/rate limit -> **WAF**؛ كشف التهديدات من السجلات -> **GuardDuty**؛ ثغرات EC2/ECR/Lambda -> **Inspector**؛ بيانات S3 الحساسة -> **Macie**؛ السبب الجذري -> **Detective**؛ اللوحة المركزية -> **Security Hub**.
- تذكّر أن **Trusted Advisor** يوصي بإغلاق الثغرات الأمنية، بينما يوفّر **AWS Marketplace** حلول أمان الشركاء.
:::

## فرز الحادث حسب السؤال الذي يجب أن تجيب عنه الأدلة

بالنسبة لارتفاع الزيارات يوم الثلاثاء، افصل أولاً بين حماية التوافر وقواعد طلبات الويب. توفّر AWS Shield Standard حماية DDoS تلقائية، بينما تُعد AWS WAF قائمة ACL ويب قابلة للضبط يمكنها مطابقة خصائص طلبات HTTP وHTTPS وتطبيق قواعد السماح أو الحظر أو العد أو التقييد بالمعدل. وليست قاعدة WAF بديلاً عن تخفيف هجمات الشبكة والنقل. وإذا طلب المتطلب ميزة Shield Advanced مدفوعة أو فريق استجابة، فتحقق من العقد الحالي وأهلية المورد بدلاً من افتراض شمولها في Standard. يتمثل دليل المشغل في المورد المحمي والتغطية الحالية ولوحة المراقبة أو سجل الأحداث، وليس في اختبار يغرق الإنتاج عمداً.

بالنسبة لتنبيه بيانات الاعتماد المسربة يوم الأربعاء، فهو تذكرة كشف واستجابة. يحلل Amazon GuardDuty الإشارات الأمنية ويُصدر ملاحظات حول النشاط المشبوه؛ لكنه لا يصلح التطبيق الذي يستخدم بيانات الاعتماد ولا يثبت تلقائياً أي موظف كان يملك المفتاح. احتفظ بمعرف الملاحظة والحساب وRegion والهوية أو المورد المتأثر ووقت الرصد الأول والخطورة، ثم استخدم عملية استجابة معتمدة لتحديد الهوية واحتواء الوصول. لا تنسخ بيانات الاعتماد إلى التذكرة ولا تعد تمثيل النشاط المشبوه. وإذا كان السؤال يتعلق بما إذا كانت حزمة برمجية تعاني من ثغرة معروفة، فإن Amazon Inspector هو الفاحص الأنسب.

ينطبق تقرير المكتبة القديمة يوم الخميس أيضاً على Inspector، الذي يكتشف باستمرار مثيلات EC2 وصور حاويات ECR ودوال Lambda المدعومة ويبلغ عن الثغرات أو التعرض الشبكي غير المقصود. يجب على الفريق التحقق من كون الأصل المتأثر ضمن النطاق، وتحديد الحزمة المثبتة ومالك المعالجة، وتأكيد الملاحظة بعد التصحيح المعتمد. لا يُعد Inspector كاشف تهديدات مبنياً على السجلات، كما أن نتيجة "لا توجد ملاحظات" لا تثبت فحص كل حزمة أو أصل غير مدعوم أو تبعية تطبيقية.

تقع مسألة خصوصية معرفات العملاء في S3 ضمن نطاق Amazon Macie، الذي يساعد في اكتشاف البيانات الحساسة في S3 وتقييم أمان الحاويات ووضع الوصول. تتطلب كل ملاحظة مراجعة مالك بيانات مخوّل لتقييم الكائن والاستخدام المتوقع ومسار الوصول. تصنيف البيانات الحساسة لا يساوي فحص الثغرات أو قاعدة حظر، وتجنب نسخ بيانات عملاء حقيقية إلى تمرين تدريبي؛ واستبدلها بسجل ملاحظة وهمي يضم اسم الحاوية وRegion ووقت الاكتشاف والمالك.

يؤدي **AWS Security Hub** و**AWS Security Hub CSPM** دورين مترابطين لكن متمايزين في وثائق AWS الحديثة: يوفّر Security Hub للفرق تجربة موحدة لترتيب أولوية الملاحظات والاستجابة لها، بينما يقيّم Security Hub CSPM الوضع الأمني مقابل المعايير وأفضل الممارسات. ويمكن لملاحظات GuardDuty وInspector التدفق إلى تجربة Security Hub الأوسع. قد يستخدم الامتحان الأساسي المصطلح المألوف AWS Security Hub للملاحظات المركزية، لكن تذكرة التشغيل يجب أن تسمي الخدمة أو الميزة الدقيقة التي أنتجت الملاحظة.

يجب أن يوضح سجل الفرز الموجز: ما الذي حدث، وأي خدمة تقدّم الدليل الأول، وما الذي يمكنها إثباته، وما الذي لا تستطيع إثباته. عند ظهور أعراض DDoS، دوّن المورد والتوافر قبل اختيار أدلة Shield أو WAF. وعند شذوذ IAM، احتفظ بسياق ملاحظة GuardDuty ونشاط CloudTrail. وعند ظهور CVE، افحص أدلة الأصل والحزمة من Inspector. وعند وجود بيانات S3 حساسة، وجّه ملاحظة Macie إلى مالك البيانات. يساعد Security Hub في ترتيب الأولويات عبر هذه السجلات، بينما يقدم Trusted Advisor توصيات الحساب ويعرض AWS Marketplace منتجات الشركاء، ولا يغني أي منهما عن التحقيق في الملاحظة الأولية.

أبقِ هذا الدرس دفاعياً ومركزاً على اختيار الخدمة فقط. الاستجابة الصحيحة لأي تنبيه هي حفظ الأدلة المعتمدة واتباع خطة الاستجابة للحوادث وطلب موافقة مالك الخدمة على الاحتواء. لا ينبغي أن يتضمن المثال التعليمي حركة هجوم أو شيفرة استغلال أو خطوات جمع بيانات اعتماد أو تعليمات لفحص نقطة نهاية حقيقية. تكفي ملاحظة مسماة ومقتطف سجل غير ضار وحالة قبل وبعد لتعليم كيفية اختيار الخدمة وتقييم المسؤولية.

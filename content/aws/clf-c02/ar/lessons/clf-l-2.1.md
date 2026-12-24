---
id: clf-l-2.1
exam: clf-c02
exam_version: "exam guide revision 1.3 (2026-10-29), latest on the revisions page"
objective_ids: [clf-2.1]
lang: ar
title: "نموذج المسؤولية المشتركة في AWS: أمان السحابة والأمان في السحابة"
summary: "ما الذي تؤمّنه AWS، وما الذي يؤمّنه العميل، وكيف يتحرك الخط الفاصل بين Amazon EC2 وAmazon RDS وAWS Lambda وAmazon S3، وما الضوابط المشتركة."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/whitepapers/latest/aws-risk-and-compliance/shared-responsibility-model.html
    title: "Shared responsibility model (AWS Risk and Compliance whitepaper)"
    checked: 2026-11-24
    expect: ["security of the cloud", "security in the cloud"]
  - url: https://aws.amazon.com/compliance/shared-responsibility-model/
    title: "Shared Responsibility Model (AWS compliance page)"
    checked: 2026-11-24
    expect: ["Security in the Cloud"]
  - url: https://docs.aws.amazon.com/wellarchitected/latest/framework/sec-shared-responsibility.html
    title: "The shared responsibility model for security (AWS Well-Architected)"
    checked: 2026-12-24
    expect: ["guest operating system", "database engine", "Customers are responsible for managing their data"]
  - url: https://docs.aws.amazon.com/lambda/latest/dg/runtime-management-configure-settings.html
    title: "Managing Lambda runtime updates (AWS Lambda Developer Guide)"
    checked: 2026-12-24
    expect: ["Auto runtime update mode", "publishing updated base images"]
  - url: https://docs.aws.amazon.com/AmazonRDS/latest/UserGuide/USER_WorkingWithAutomatedBackups.BackupRetention.html
    title: "Backup retention period (Amazon RDS User Guide)"
    checked: 2026-12-24
    expect: ["backup retention period", "can't disable automated backups"]
  - url: https://docs.aws.amazon.com/AmazonS3/latest/userguide/default-bucket-encryption.html
    title: "Configuring default encryption (Amazon S3 User Guide)"
    checked: 2026-12-24
    expect: ["new objects are automatically encrypted", "AWS Key Management Service"]
  - url: https://docs.aws.amazon.com/aws-certification/latest/cloud-practitioner-02/clf-02-revisions.html
    title: "CLF-C02 exam guide revisions"
    checked: 2026-12-24
    expect: ["1.3", "October 29, 2026"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
:::brief انطلاق تدقيق الأمان لشركة تقنية مالية
يطرح مدقق خارجي على شركة تقنية مالية ناشئة ثلاثة أسئلة دقيقة: *من يحدّث نظام Linux على خوادم الويب في Amazon EC2؟ ومن يحدّث محرك PostgreSQL على Amazon RDS؟ ومن يتحكم فيما إذا كانت حاوية Amazon S3 الخاصة بكشوف العملاء عامة؟* الإجابة بعبارة "AWS تتولى الأمان" ترسب فوراً؛ فكل إجابة تنبع مباشرة من **نموذج المسؤولية المشتركة في AWS (Shared Responsibility Model)**.
:::

## أمان السحابة (AWS) مقابل الأمان داخل السحابة (العميل)

تقسّم AWS أمن السحابة بوضوح إلى نصفين:
- **تملك AWS أمان السحابة (Security OF the Cloud)**: حراس مراكز البيانات المادية وضوابط البيئة، والخوادم والأقراص والموجهات المادية، والبنية التحتية العالمية (Regions وAZs وEdge locations)، وبرامج المحاكاة الافتراضية (hypervisors)، وطبقات برمجيات الخدمات المُدارة.
- **يملك العميل الأمان داخل السحابة (Security IN the Cloud)**: تصنيف بيانات العميل وخيارات التشفير، ومستخدمي وأدوار **IAM** وMFA، وقواعد جدار حماية الشبكة (Security Groups وNetwork ACLs)، وأنظمة التشغيل الضيفة على EC2، وشيفرة التطبيقات، وإعدادات الوصول العام.

```oca-walkthrough
{
  "id": "clf-l-2-1-shared-resp-flow",
  "mode": "flow",
  "platform": "AWS Shared Responsibility Model",
  "title": "كيف ينتقل خط أمان السحابة مقابل الأمان داخل السحابة عبر خدمات AWS",
  "caption": "مع انتقالك من Amazon EC2 إلى RDS ثم Lambda وS3، تدير AWS قدراً أكبر من الطبقات، ومع ذلك تبقى بيانات العميل وصلاحيات IAM وخيارات التشفير دائماً من مسؤولية العميل.",
  "trademark": "Original OpenCert Academy architectural diagram based on AWS documentation. Amazon Web Services and AWS are trademarks of Amazon.com, Inc. or its affiliates. OpenCert Academy is not affiliated with or endorsed by Amazon Web Services.",
  "nodes": [
    { "id": "ec2", "role": "Infrastructure (IaaS)", "label": "Amazon EC2" },
    { "id": "rds", "role": "Managed DB", "label": "Amazon RDS" },
    { "id": "lam", "role": "Serverless", "label": "AWS Lambda" },
    { "id": "s3", "role": "Abstracted Storage", "label": "Amazon S3" }
  ],
  "edges": [
    { "from": "ec2", "to": "rds", "label": "AWS تتولى نظام التشغيل ومحرك القاعدة" },
    { "from": "rds", "to": "lam", "label": "AWS تتولى بيئة التشغيل والتوسع" },
    { "from": "lam", "to": "s3", "label": "AWS تتولى طبقة التخزين" }
  ],
  "steps": [
    {
      "label": "1. Amazon EC2: يحدّث العميل نظام التشغيل الضيف ويضبط Security Groups",
      "note": "تؤمّن AWS مركز البيانات المادي وعتاد المضيف وhypervisor. بينما يحدّث العميل نظام Linux أو Windows الضيف ويضبط Security Groups ويدير IAM ويشفّر البيانات.",
      "activeNodes": ["ec2"],
      "states": { "ec2": "نظام التشغيل الضيف = العميل" },
      "badge": "الأكثر مرونة، وأعلى حصة تشغيلية على العميل"
    },
    {
      "label": "2. Amazon RDS: تحدّث AWS نظام المضيف ومحرك القاعدة ضمن نافذتك",
      "note": "تدير AWS تحديثات المحرك والنسخ الاحتياطي التلقائي عند تفعيله. يراجع العميل نافذة الصيانة ومدة الاحتفاظ بالنسخ الاحتياطية ويختبر الاستعادة ويدير مستخدمي القاعدة وSecurity Groups والتشفير والبيانات.",
      "activeNodes": ["ec2", "rds"],
      "activeEdge": "ec2->rds",
      "states": { "rds": "محرك القاعدة = AWS" },
      "badge": "يظل العميل مالكاً لقواعد جدار حماية القاعدة والتشفير والمستخدمين"
    },
    {
      "label": "3. AWS Lambda: تحافظ AWS على المنصة وبيئات التشغيل المُدارة",
      "note": "تدير AWS المضيفات الأساسية. تستخدم هذه الدالة بيئة تشغيل مُدارة في وضع Auto. أما مالك الدالة القائمة على حاوية فيعيد بناء الصورة ونشرها. وتبقى شيفرة التطبيق والتبعيات وIAM والبيانات مسؤولية العميل.",
      "activeNodes": ["rds", "lam"],
      "activeEdge": "rds->lam",
      "states": { "lam": "الشيفرة وIAM = العميل" },
      "badge": "لا خوادم لتحديثها، لكن الشيفرة وصلاحيات IAM تبقى لك"
    },
    {
      "label": "4. Amazon S3: يملك العميل Bucket Policies وBlock Public Access والبيانات",
      "note": "تدير AWS التخزين وتشفّر الكائنات الجديدة في حالة السكون. يراجع العميل S3 Block Public Access وسياسات الحاويات ويختار مفاتيح AWS KMS المطلوبة ويصنّف البيانات.",
      "activeNodes": ["lam", "s3"],
      "activeEdge": "lam->s3",
      "states": { "s3": "البيانات والوصول = العميل دائماً" },
      "badge": "البيانات والوصول (IAM) وخيارات التشفير لا تنتقل إلى AWS أبداً"
    }
  ]
}
```

## الضوابط الموروثة والمشتركة والخاصة بالعميل

| فئة الضابط | المعنى | أمثلة عملية من امتحان AWS |
|---|---|---|
| **الضوابط الموروثة (Inherited controls)** | ضوابط يرثها العميل بالكامل من AWS (ومثبتة عبر تقارير **AWS Artifact**) | بطاقات الدخول المادي لمراكز البيانات، والحراس، والتكييف، وإتلاف الوسائط المادية |
| **الضوابط المشتركة (Shared controls)** | يطبّق كل من AWS والعميل الضابط على طبقته الخاصة | **إدارة التحديثات (Patch management)** (AWS تحدّث المضيفات وأنت تحدّث نظام EC2 الضيف)، و**إدارة التكوين**، و**التوعية والتدريب** |
| **ضوابط خاصة بالعميل (Customer-specific)** | يملكها العميل وحده داخل تطبيقه وحسابه | تصنيف البيانات الخاصة بالخدمة، وS3 Block Public Access، وسياسات IAM، وأمان شيفرة التطبيق |

تحقق من حماية الوصول العام لـ S3 على مستوى الحساب لدعم أدلة التدقيق:

```bash
aws s3control get-public-access-block --account-id 111122223333
```

:::predict توقع قبل التحقق: ينشر مهندس مثيل **Amazon EC2** يعمل بنظام Ubuntu ومثيل **Amazon RDS** يعمل بنظام PostgreSQL. من المسؤول عن تطبيق تحديثات أمان Linux على EC2، ومن يطبّق تحديثات محرك PostgreSQL على RDS؟
**1. العميل** يحدّث نظام التشغيل الضيف Ubuntu على **Amazon EC2** (Security *in* the Cloud). **2. AWS** تطبّق تحديثات محرك PostgreSQL على **Amazon RDS** خلال نافذة الصيانة التي يختارها العميل (Security *of* the Cloud).
:::

:::warning فخاخ نموذج المسؤولية المشتركة في الامتحان
- **الاعتقاد بأن AWS تحدّث أنظمة التشغيل الضيفة على EC2**: تتوقف AWS عند مستوى hypervisor في EC2؛ وتحديث نظام التشغيل الضيف دائماً مسؤولية العميل.
- **افتراض أن إعدادات الوصول العام في S3 مسؤولية AWS**: سياسات الحاويات وإعدادات Block Public Access هي تكوين خاص بالعميل حصراً.
- **نسيان الضوابط المشتركة**: **Patch management** و**Configuration management** و**Awareness & training** تمتد دائماً بين AWS والعميل.
:::

:::exam-lens نقاط مراجعة CLF-C02 Domain 2 (clf-2.1)
- استخدم العبارات الدقيقة: **AWS = Security OF the Cloud** (المادي، والعتاد، والبنية العالمية، وhypervisor، وطبقة الخدمات المُدارة)؛ **Customer = Security IN the Cloud** (البيانات، وIAM، ونظام التشغيل الضيف، وSecurity Groups/NACLs، وخيارات التشفير).
- احفظ **الضوابط المشتركة الثلاثة**: **Patch management** و**Configuration management** و**Awareness and training**.
- تذكّر أن **بيانات العميل** و**وصول IAM** و**خيارات التشفير** تبقى مسؤولية العميل عبر كل خدمات AWS.
:::

## تطبيق حدود المسؤولية على أربع خدمات

استخدم نوع حمل العمل ونوع الخدمة لتحديد الحد الفاصل؛ فاسم الخدمة وحده لا يلغي مهام العميل.

| بند التدقيق | مسؤولية AWS | مسؤولية العميل | دليل قبول مفيد |
|---|---|---|---|
| Amazon EC2 | المرافق المادية وعتاد المضيف والشبكة والمحاكاة الافتراضية | تحديث نظام Linux أو Windows الضيف وحزم التطبيق وضبط Security Group ووصول IAM والبيانات | جرد التحديثات الحالي وقواعد الدخول المعتمدة والدور المسند وإعداد تشفير البيانات |
| Amazon RDS | البنية التحتية الأساسية ونظام تشغيل المضيف وصيانة محرك قاعدة البيانات المُدار | مستخدمو القاعدة وصلاحياتهم والبيانات وقواعد الشبكة وخيارات التشفير واختيار نافذة الصيانة | إصدار المحرك ونافذة الصيانة ومراجعة مستخدمي القاعدة ونطاق Security Group وحالة التشفير |
| AWS Lambda | الخوادم الأساسية ونظام التشغيل ومنصة التنفيذ المُدارة | شيفرة الدالة وتكوين المشغلات وصلاحيات دور التنفيذ وبيانات التطبيق وإعدادات الدالة المدعومة | نطاق المشغل وسياسة الدور وسجل إصدار الشيفرة ونتائج اختبار المدخلات والمخرجات |
| Amazon S3 | بنية خدمة التخزين وآليات المتانة | تصنيف البيانات والوصول إلى الكائنات وسياسة الحاوية وBlock Public Access وتكوين التشفير | مراجعة سياسة الحاوية والوصول العام وتكوين التشفير وموافقة المالك على الوصول |

هذا الجدول أداة مساعدة لاتخاذ القرار وليس نقل مسؤولية قانونية. في RDS تستطيع AWS إدارة منصة المحرك وعملية الصيانة، لكن العميل ما يزال يدير مستخدمي القاعدة ومحتواها. ونافذة الصيانة خيار جدولة للعميل وليست إذناً بتجاهل تحديث متاح. وفي EC2 يدير العميل نظام التشغيل الضيف حتى لو شغّلت AWS طبقة hypervisor؛ كما أن تثبيت وكيل مراقبة أو حزمة برمجية لا ينقل صيانة الضيف إلى AWS.

سجّل وضع تحديث بيئة تشغيل Lambda أو بصمة صورة الحاوية مع كل إصدار شيفرة. في Lambda تصف كلمة serverless عمليات البنية التحتية التي تنفذها AWS، لكنها لا تعني انتقال شيفرة العميل أو دور التنفيذ أو صلاحيات مصدر الأحداث أو التبعيات أو بيانات المخرجات إلى مسؤولية AWS. فدور تنفيذ واسع أكثر من اللازم قد يكشف البيانات نفسها حتى لو عملت الشيفرة على بنية مُدارة بالكامل. وفي S3 لا تحدد متانة التخزين ما إذا كان كائن عميل معيّن يجب أن يكون عاماً أو من يحق له قراءته.

قبل تدقيق الشركة المالية، أدرج كل ضابط حسب المورد والمالك. في EC2 سمِّ الفريق المسؤول عن تحديث الضيف والجهة المعتمدة لقواعد الدخول. وفي RDS حدّد نافذة صيانة المحرك ومدير القاعدة الذي يراجع الصلاحيات. وفي Lambda سجّل مالك الشيفرة ومالك دور التنفيذ. وفي S3 سجّل مالك البيانات ومن يراجع الوصول العام. أي ضابط مكتوب أمامه "AWS" دون مسار دليل محدد للخدمة ليس إجابة تدقيق كافية.

يمكن للفحص للقراءة فقط دعم هذه المراجعة، لكن لكل نتيجة نطاق محدود. استعلام S3 Block Public Access على مستوى الحساب الموضح سابقاً يعرض تكوين الحساب لا كل سياسة حاوية أو نقطة وصول أو هوية عمل. الاستجابة الناجحة تثبت فقط أن المستدعي استطاع قراءة ذلك الإعداد في تلك اللحظة، ولا تثبت أن كل مسار بيانات خاص. سجّل الحساب والمنطقة وقارن إعدادات مستوى المورد واحفظ النتيجة لدى مالك الضابط الصحيح.

يشمل النموذج المشترك أيضاً الضوابط المشتركة: تحدّث AWS بنيتها وتطبّق التحديثات الضيفة أنت على EC2؛ تضبط AWS بنيتها وتضبط أنت قاعدة البيانات وتطبيقك؛ تدرّب AWS موظفيها وتدرّب أنت موظفيك. توضح هذه الأمثلة فئة مشتركة بطبقات تنفيذ متمايزة وليست مهمة واحدة ينفذها الطرفان معاً.

### مراجعة التغييرات دون ادعاء أكثر مما تثبته الأدلة

في مراجعة الضوابط الفصلية القادمة، يصدّر مالك الخدمة جرد الموارد المعتمد ويختار مثالاً من كل خدمة. يوقّع فريق البنية على سجل تحديث EC2 الضيف ويؤكد أن Security Group لا يسمح إلا بالدخول المطلوب. يسجّل مالك القاعدة إصدار محرك RDS ونافذة الصيانة المعتمدة ومراجعة المستخدمين وخيار التشفير. يسجّل مالك التطبيق إصدار Lambda المنشور والأحداث القادرة على استدعائه والإجراءات المسموح بها لدور التنفيذ. ويراجع مالك البيانات سياسة حاوية S3 وإعداد Block Public Access وعينة من مسارات البيانات المعتمدة، مع ذكر الحساب والمنطقة ومعرف المورد ووقت الملاحظة والمراجع في كل دليل.

إذا غاب تحديث على EC2، تكون المتابعة الأولى مع فريق العميل المسؤول عن نظام التشغيل الضيف. وإذا كانت صيانة RDS معلقة، يتحقق مالك الخدمة من الجدول الزمني مع مالك القاعدة. وإذا احتوى دور Lambda على إجراء غير متوقع، يراجع مالك الدالة علاقة الثقة وسياسة الصلاحيات بشكل منفصل. وإذا كان كائن S3 متاحاً بشكل غير متوقع، راجع سياسة IAM وسياسة الحاوية ونقطة الوصول وإعدادات منع الوصول العام بدلاً من افتراض أن بنية AWS تقرر الجمهور المقصود.

تساعد هذه الأدلة أيضاً المدقق في التمييز بين عطل تشغيلي وإخفاق في ملكية الضابط. تُوثَّق ضوابط مرافق AWS والمحاكاة الافتراضية عبر AWS Artifact ومواد الضمان، بينما تأتي سجلات التحديثات ومراجعة IAM وتكوين التشفير وتصنيف البيانات من حسابات وإجراءات العميل نفسه. ولا يغلق تقرير يثبت أحد جانبي النموذج ضابطاً مفتوحاً في الجانب الآخر.

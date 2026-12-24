---
id: clf-l-2.2
exam: clf-c02
exam_version: "exam guide revision 1.3 (2026-10-29), latest on the revisions page"
objective_ids: [clf-2.2]
lang: ar
title: "الأمان والحوكمة والامتثال: Artifact والتشفير وCloudTrail وConfig"
summary: "أين تجد تقارير الامتثال الخاصة بـ AWS، وكيف تُشفَّر البيانات أثناء النقل وفي حالة السكون باستخدام AWS KMS، وأي الخدمات تسجّل النشاط والتكوين وأدلة التدقيق."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/artifact/latest/ug/what-is-aws-artifact.html
    title: "What is AWS Artifact? (AWS documentation)"
    checked: 2026-11-24
    expect: ["on-demand downloads of aws security and compliance documents"]
  - url: https://docs.aws.amazon.com/kms/latest/developerguide/overview.html
    title: "AWS Key Management Service (AWS documentation)"
    checked: 2026-11-24
    expect: ["create and control the keys used to encrypt and sign your data"]
  - url: https://docs.aws.amazon.com/awscloudtrail/latest/userguide/cloudtrail-user-guide.html
    title: "What Is AWS CloudTrail? (AWS documentation)"
    checked: 2026-11-24
    expect: ["auditing"]
  - url: https://docs.aws.amazon.com/config/latest/developerguide/WhatIsConfig.html
    title: "What Is AWS Config? (AWS documentation)"
    checked: 2026-11-24
    expect: ["configuration"]
  - url: https://docs.aws.amazon.com/audit-manager/latest/userguide/what-is.html
    title: "What is AWS Audit Manager? (AWS documentation)"
    checked: 2026-11-24
    expect: ["evidence"]
  - url: https://docs.aws.amazon.com/awscloudtrail/latest/userguide/view-cloudtrail-events.html
    title: "Working with CloudTrail event history"
    checked: 2026-12-24
    expect: ["past 90 days", "management events", "data events"]
  - url: https://docs.aws.amazon.com/config/latest/developerguide/config-concepts.html
    title: "AWS Config terminology and concepts"
    checked: 2026-12-24
    expect: ["configuration history", "AWS Config rule", "COMPLIANT"]
  - url: https://docs.aws.amazon.com/kms/latest/developerguide/data-protection.html
    title: "Data protection in AWS KMS"
    checked: 2026-12-24
    expect: ["Encryption at rest", "Encryption in transit"]
  - url: https://docs.aws.amazon.com/aws-certification/latest/cloud-practitioner-02/clf-02-revisions.html
    title: "CLF-C02 exam guide revisions"
    checked: 2026-12-24
    expect: ["1.3", "October 29, 2026"]
  - url: https://docs.aws.amazon.com/cli/latest/reference/cloudtrail/lookup-events.html
    title: "lookup-events (AWS CLI command reference)"
    checked: 2026-12-24
    expect: ["within the last 90 days", "--lookup-attributes", "--region"]
  - url: https://docs.aws.amazon.com/cli/latest/reference/configservice/get-resource-config-history.html
    title: "get-resource-config-history (AWS CLI command reference)"
    checked: 2026-12-24
    expect: ["--resource-type", "--resource-id", "configurationItems"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
:::brief قائمة تحقق تقييم PCI DSS السنوي
يجب على معالج مدفوعات يستعد لتدقيق PCI DSS تقديم ثلاثة مستندات بسرعة: (1) إثبات مستقل بأن بنية AWS التحتية الأساسية تلبي متطلبات PCI DSS، و(2) إثبات أن بيانات البطاقات المخزنة مشفرة بمفاتيح يتحكم فيها العميل، و(3) جدول زمني يوضح *من* فتح منفذ Security Group في الرابع عشر من الشهر الماضي بالإضافة إلى *كيف* كان شكل Security Group قبل التغيير وبعده. يطابق كل سؤال خدمة حوكمة مخصصة في AWS.
:::

## مطابقة خدمات الامتثال والتشفير والتدقيق مع الأسئلة الدقيقة

| سؤال التدقيق أو الحوكمة | خدمة AWS | حقائق الامتحان الأساسية |
|---|---|---|
| *"أين أحمّل تقارير تدقيق AWS مثل SOC وISO وPCI DSS وأوقّع اتفاقية BAA؟"* | **AWS Artifact** | تنزيل ذاتي **مجاني** عند الطلب لتقارير الأمان والامتثال والاتفاقيات الخاصة بـ AWS (يثبت جانب **AWS** فقط) |
| *"كيف ننشئ ونتحكم في المفاتيح التي تشفّر البيانات في حالة السكون في S3 وEBS وRDS؟"* | **AWS KMS** | إدارة مفاتيح مدعومة بالعتاد (**AWS owned** أو **AWS managed** أو **Customer managed keys** مع سياسات وتدوير مخصص؛ ولا يغادر المفتاح KMS كنص واضح أبداً) |
| *"من نفّذ استدعاء API المسمى `AuthorizeSecurityGroupIngress` ومتى ومن أي عنوان IP؟"* | **AWS CloudTrail** | يسجّل نشاط API ووحدة التحكم وCLI وSDK؛ ويحتفظ **Event History** بـ **90 يوماً** مجاناً؛ وأنشئ **organization trail** إلى S3 (أو CloudTrail Lake) للاحتفاظ طويل الأمد |
| *"كيف كان شكل Security Group `sg-0a1b` قبل التغيير وبعده وهل يخالف قواعدنا؟"* | **AWS Config** | يسجّل **تاريخ تكوين** الموارد بمرور الوقت؛ وتقيّم **Config rules** و**Conformance Packs** الامتثال المستمر |
| *"كيف يؤدي API الآن وهل يجب تنبيه فريق العمليات؟"* | **Amazon CloudWatch** | **مقاييس وسجلات وتنبيهات** تشغيلية (وليس سجل تدقيق API) |
| *"كيف نجمع الأدلة باستمرار ونربطها بأطر PCI DSS أو HIPAA؟"* | **AWS Audit Manager** | جمع آلي ومستمر لأدلة التدقيق مربوط مباشرة بأطر الامتثال |
| *"كيف نجمّع ملاحظات الأمان عبر الحسابات في لوحة واحدة؟"* | **AWS Security Hub** | رؤية مركزية للوضع الأمني تجمع GuardDuty وInspector وMacie وفحوص المعايير |

للحوكمة متعددة الحسابات على نطاق واسع، اجمع هذه الأدوات مع **AWS Organizations** (**Service Control Policies / SCPs** لضبط أقصى حدود الصلاحيات للحسابات) و**AWS Control Tower** (إعداد بيئة هبوط مؤتمتة بضوابط جاهزة).

## التشفير أثناء النقل وفي حالة السكون وأنواع مفاتيح AWS KMS

- **أثناء النقل (In transit)**: فرض **TLS** بين العملاء وموازنات الحمل ونقاط نهاية AWS وقواعد البيانات الداخلية.
- **في حالة السكون (At rest)**: تشفّر Amazon S3 الكائنات الجديدة افتراضياً؛ واربط EBS وRDS وS3 مع **AWS KMS** لحوكمة مركزية للمفاتيح:
  - **AWS owned keys**: تديرها AWS بشفافية عبر الحسابات (دون رؤية للمفتاح أو تكلفة إضافية).
  - **AWS managed keys**: تُنشأ داخل حسابك لخدمة AWS محددة (قابلة للعرض والتدقيق وتدير AWS سياستها).
  - **Customer managed keys**: تحكم كامل للعميل في **سياسات المفاتيح** وجداول التدوير والتمكين والتعطيل وسجلات استخدام CloudTrail (مثالية لأدلة PCI DSS).

## الاستعلام عن تغييرات API أثناء تحقيق التدقيق

يحتاج التدقيق إلى سجلين منفصلين. يبيّن CloudTrail إجراء API والجهة التي استدعته، وقد يتضمن سجل الحدث الكامل عنوان IP المصدر أيضاً. بينما يبيّن AWS Config تكوينات الموارد المسجلة ونتائج القواعد المنطبقة. قارن السجلين ضمن Region والنافذة الزمنية نفسها قبل نسب التغيير إلى جهة محددة.

:::predict توقع قبل التحقق: يحتاج مدقق إلى التاريخ المسجل لمجموعة أمان EC2 خلال الأشهر الستة الماضية وتقييم ما إذا كانت وحدات EBS تلبي قاعدة التشفير الخاصة بالحساب. أي خدمة في AWS تعالج الأمرين؟
**AWS Config.** يجب أن يكون المسجّل قد غطى الموارد والمنطقة والفترة المطلوبة. يعرض تاريخ التكوين الحالات المسجلة للمورد، وتقيّم القاعدة المضبوطة تشفير EBS. استخدم CloudTrail عندما يحتاج المدقق إلى تحديد منفّذ استدعاء API.
:::

:::warning فخاخ الامتثال والتدقيق في الامتحان
- **اعتبار AWS Artifact دليلاً على امتثال تطبيقك الخاص**: يغطي Artifact **البنية التي تديرها AWS** فقط؛ وتحقق أيضاً من قائمة *Services in Scope* لكل برنامج امتثال.
- **الخلط بين CloudTrail وConfig وCloudWatch**: **CloudTrail = من فعل ماذا (تدقيق API)**؛ **Config = كيف كان شكل المورد والامتثال للقواعد**؛ **CloudWatch = مقاييس الأداء والسجلات والتنبيهات**.
- **الاعتماد فقط على CloudTrail Event History لتدقيق مدته عام**: يحتفظ Event History بـ **90 يوماً** فقط؛ اضبط **trail** يكتب إلى S3 للاحتفاظ لعدة سنوات.
:::

:::exam-lens نقاط مراجعة CLF-C02 Domain 2 (clf-2.2)
- تعرّف على **AWS Artifact** (تنزيل مجاني لتقارير الامتثال والاتفاقيات) و**AWS Audit Manager** (جمع مستمر لأدلة الأطر التنظيمية).
- افصل بين **CloudTrail** (تدقيق نشاط API وEvent History لمدة 90 يوماً مقابل trail إلى S3)، و**AWS Config** (الخط الزمني للتكوين وقواعد الامتثال)، و**CloudWatch** (المقاييس والسجلات والتنبيهات التشغيلية).
- احفظ **AWS KMS** لإنشاء والتحكم بمفاتيح التشفير (**AWS owned** و**AWS managed** و**Customer managed**) وTLS للتشفير أثناء النقل.
:::

## فصل أدلة التدقيق عن تقييم التكوين

يطرح المدقق سؤالين مختلفين حول مجموعة الأمان `sg-0a1b`: من استدعى API الذي غيّرها، وكيف كان شكل المورد قبل الاستدعاء وبعده. يمثل CloudTrail سجل النشاط؛ ويمكن لحدث إدارة أن يُظهر وقت الحدث والمنفّذ وعنوان المصدر وعملية API وتفاصيل الطلب. أما AWS Config فهو خدمة تاريخ تكوين الموارد وتقييم القواعد؛ ويمكن لخطه الزمني عرض عناصر التكوين المسجلة بمرور الوقت، كما يمكن لقاعدة Config تصنيف المورد كـ `COMPLIANT` أو `NON_COMPLIANT` مقابل فحص محدد. ولا تحدد نتيجة Config بمفردها الإنسان الذي أجرى التغيير؛ لذا اربط الوقت ومعرف المورد وRegion عبر مصدري الأدلة.

يتوافر سجل CloudTrail Event history دون إنشاء trail ويعرض ما يصل إلى 90 يوماً من أحداث الإدارة في Region واحدة، لكنه لا يعرض أحداث البيانات مثل كل عملية قراءة كائن في S3. لذا لا يمكن إكمال تحقيق مدته ستة أشهر من عرض Event history الحالي وحده؛ إذ تحتاج المؤسسة إلى trail أو مخزن بيانات أحداث مهيأ مسبقاً بالاحتفاظ وأنواع الأحداث المطلوبة قبل الحادثة، لأن السجلات لا تُجمع بأثر رجعي. كما يثبت سجل CloudTrail تنفيذ طلب API، لكنه لا يثبت بقاء المورد الناتج في حالة ممتثلة بعد ذلك.

تمتلك أدلة AWS Config شرطها المسبق أيضاً؛ إذ يجب تفعيل المسجّل (recorder) لنوع المورد وRegion المطلوبين. إذا لم تكن مجموعة الأمان مسجلة فقد لا يوجد تاريخها الكامل. ويجيب وضع قاعدة Config الحالي وعناصر التكوين التاريخية عن سؤالين مختلفين: تقيّم حالة الامتثال الشروط الحالية أو المجدولة، بينما يصف عنصر التكوين الحالة المسجلة للمورد. ينبغي للمدقق الاحتفاظ باسم القاعدة ومعرف المورد ووقت الالتقاط ونتيجة الامتثال والملاحظة الدقيقة المستخدمة.

استخدم طلبات للقراءة فقط داخل حساب التدقيق المعتمد. للنشاط الإداري الحديث، قيّد البحث بالحدث وRegion المتوقعين ثم قارن الطابع الزمني مع الخط الزمني في Config. وللحصول على تاريخ مورد، استخدم نوع المورد ومعرفه دون تفريغ تكوينات حساب غير ذات صلة في التذكرة. إذا أعاد أي استدعاء خطأ AccessDenied، فاحتفظ بالخطأ واطلب من مالك الحساب دوراً مخصصاً للأدلة بدلاً من طلب صلاحيات كتابة واسعة.

التشفير ضابط مستقل عن أدلة الحوكمة. يحمي TLS البيانات أثناء التواصل بين العميل والخدمة، بينما يدعم مفتاح KMS التشفير في حالة السكون لمورد متكامل. إنشاء مفتاح KMS لا يطبّقه تلقائياً على كل حاوية S3 أو وحدة EBS أو قاعدة RDS؛ بل يجب التحقق من إعداد التشفير الفعلي للمورد ومن سياسة المفتاح أو صلاحيات الخدمة اللازمة لاستخدامه. تمنح المفاتيح المُدارة من العميل تحكماً إضافياً في السياسة ودورة الحياة، لكنها تنشئ أيضاً مسؤولية تشغيلية لتجنب تعطيل أو حذف مفتاح يحمي بيانات حية.

يجيب AWS Artifact عن سؤال تدقيق مختلف تماماً، إذ يوفّر تقارير واتفاقيات امتثال AWS التي يمكن للمدقق مراجعتها لفهم ضوابط AWS والاتفاقيات التي قد يقبلها العميل. لا تصادق تلك المستندات على تطبيق العميل ولا تثبت امتثال تكوين حسابه. احتفظ بعنوان التقرير وفترة التغطية والخدمات المشمولة وحالة الاتفاقية ضمن حزمة الأدلة.

تتضمن حزمة الأدلة العملية لتذكرة الأشهر الستة طلب التدقيق الأصلي، والحساب وRegion، ونتيجة استعلام CloudTrail أو الأرشيف، والخط الزمني وتقييم القاعدة من Config، وملاحظة تشفير وحدة EBS. وإذا لم يغطِّ احتفاظ CloudTrail التاريخ المطلوب، فسجّل هذا القيد بدلاً من استنتاج المنفّذ من التكوين الحالي. وإذا لم يكن تسجيل Config مفعلاً، فسجّل غياب الدليل التاريخي وحدد التغطية المطلوبة مستقبلاً.

### قراءة الأدلة اللازمة للتذكرة فقط

تجلب الأوامر التالية نشاط إدارة CloudTrail الحديث والخط الزمني المسجل في Config لمجموعة أمان واحدة دون تغيير أي موارد في AWS. يقتصر CloudTrail Event history على أحداث الإدارة في Region واحدة وآخر 90 يوماً، ويقتصر استدعاء Config history على مورد واحد وصفحة نتائج قصيرة. ولإجراء تدقيق مدته ستة أشهر يجب استخدام trail أو مخزن بيانات أحداث مهيأ مسبقاً بالاحتفاظ المناسب ثم الاستعلام عن النطاق الزمني المطلوب.

```bash
aws cloudtrail lookup-events \
  --lookup-attributes AttributeKey=EventName,AttributeValue=AuthorizeSecurityGroupIngress \
  --start-time 2026-11-14T00:00:00Z --end-time 2026-11-14T23:59:59Z \
  --region eu-west-1 --max-items 20 \
  --query 'Events[].{Time:EventTime,User:Username,Event:EventName,Resources:Resources}' \
  --output table

aws configservice get-resource-config-history \
  --resource-type AWS::EC2::SecurityGroup --resource-id sg-0123456789abcdef0 \
  --region eu-west-1 --max-items 20 \
  --query 'configurationItems[].{CapturedAt:configurationItemCaptureTime,Status:configurationItemStatus}' \
  --output table
```

التاريخ النموذجي هو نافذة تدقيق وهمية؛ استبدله بالنطاق الزمني ومعرف المورد المعتمدين في حساب مخوّل. إذا كان البحث عن الأحداث فارغاً، تحقق من Region المختارة واسم الحدث والنطاق الزمني وحد الـ 90 يوماً قبل الجزم بعدم وقوع تغيير. وإذا أبلغ استعلام Config عن عدم تسجيل المورد، فلا تدّعِ وجود تاريخ نظيف، بل اسأل مالك الحساب عما إذا كان المسجّل قد غطى `AWS::EC2::SecurityGroup` آنذاك.

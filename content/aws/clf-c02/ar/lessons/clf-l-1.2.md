---
id: clf-l-1.2
exam: clf-c02
exam_version: "exam guide revision 1.3 (2026-10-29), latest on the revisions page"
objective_ids: [clf-1.2]
lang: ar
title: "التصميم الجيد على AWS: الركائز الست لإطار Well-Architected Framework"
summary: "التميز التشغيلي والأمان والموثوقية وكفاءة الأداء وتحسين التكلفة والاستدامة، ومبادئ التصميم خلفها، وكيف تحوّل مراجعة Well-Architected الملاحظات إلى تحسينات عملية."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/wellarchitected/latest/framework/welcome.html
    title: "AWS Well-Architected Framework (AWS documentation)"
    checked: 2026-11-24
    expect: ["secure, reliable, efficient, cost-effective, and sustainable"]
  - url: https://docs.aws.amazon.com/aws-certification/latest/cloud-practitioner-02/cloud-practitioner-02-domain1.html
    title: "CLF-C02 exam guide, Domain 1: Cloud Concepts"
    checked: 2026-11-24
    expect: ["Well-Architected"]
  - url: https://docs.aws.amazon.com/cli/latest/reference/wellarchitected/get-workload.html
    title: "get-workload (AWS CLI Command Reference)"
    checked: 2026-12-24
    expect: ["Get an existing workload", "ReviewOwner"]
  - url: https://docs.aws.amazon.com/wellarchitected/latest/APIReference/API_ListAnswers.html
    title: "ListAnswers API and error responses (AWS documentation)"
    checked: 2026-12-24
    expect: ["ResourceNotFoundException", "The requested resource was not found"]
  - url: https://docs.aws.amazon.com/cli/latest/reference/wellarchitected/list-answers.html
    title: "list-answers (AWS CLI Command Reference)"
    checked: 2026-12-24
    expect: ["List of answers for a particular workload and lens", "PillarId"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief مراجعة ما بعد الحادث لمنصة حجز عيادات الأسنان
تعرّضت منصة SaaS لحجز مواعيد عيادات الأسنان لحادثتين كبيرتين خلال ربع سنة واحد: قام مهندس مرهق بتعطيل موازن حمل عبر نقرة يدوية في وحدة التحكم الساعة 02:00 صباحاً، ثم تعطل خادم قاعدة بيانات وحيد دون وجود نسخة احتياطية متزامنة، مما استدعى استعادة النسخة الاحتياطية لمدة خمس ساعات. في الوقت نفسه، ارتفعت فاتورة AWS الشهرية بنسبة 40% رغم ثبات حركة الزيارات. تشغيل مراجعة **AWS Well-Architected Framework** يصنّف كل فجوة عبر **ركائزها الست** ويحوّل المفاضلات المعمارية إلى خطوات إصلاح مرتبة حسب الأولوية.
:::

## الركائز الست لإطار AWS Well-Architected Framework

يرشد **AWS Well-Architected Framework** الفرق إلى بناء أنظمة سحابية **آمنة وموثوقة وفعالة ومجدية من حيث التكلفة ومستدامة**. احفظ الركائز الست وتعرّف على أي عطل أو ممارسة فضلى تنتمي إلى كل ركيزة:

| الركيزة | التركيز الأساسي | مبادئ وممارسات التصميم المميزة | ملاحظة منصة حجز العيادات |
|---|---|---|---|
| **1. التميز التشغيلي (Operational Excellence)** | تشغيل الأنظمة ومراقبتها وتحسين العمليات باستمرار | تنفيذ العمليات كرمز، وإجراء **تغييرات متكررة وصغيرة وقابلة للعكس**، وتطوير أدلة التشغيل، والتعلم من مراجعات ما بعد الحوادث دون لوم | تعديل يدوي في وحدة التحكم على موازن حمل إنتاجي الساعة 02:00 |
| **2. الأمان (Security)** | حماية البيانات والهويات والأنظمة | أساس قوي للهوية (الحد الأدنى من الصلاحيات وMFA)، والتتبع عبر السجلات، والأمان في جميع الطبقات، والتشفير أثناء النقل وفي حالة السكون | ثلاثة مهندسين يتشاركون حساب مدير واحد |
| **3. الموثوقية (Reliability)** | التعافي التلقائي من الأعطال وتلبية الطلب | اختبار إجراءات الاستعادة، و**التعافي التلقائي من الفشل**، والتوسع الأفقي عبر عدة AZs، والتوقف عن تخمين السعة | قاعدة بيانات وحيدة دون Multi-AZ standby، ولم تُختبر الاستعادة قط |
| **4. كفاءة الأداء (Performance Efficiency)** | استخدام موارد الحوسبة بكفاءة مع تطور المتطلبات | إتاحة التقنيات المتقدمة (المُدارة وserverless)، والانتشار عالمياً خلال دقائق، وتجربة أنواع الموارد المناسبة | اختيار طبقات الحوسبة والتخزين المثلى لزمن الاستجابة |
| **5. تحسين التكلفة (Cost Optimization)** | تجنب الإنفاق غير الضروري مع تحقيق قيمة للأعمال | تطبيق الإدارة المالية السحابية، واعتماد نموذج الاستهلاك، وقياس الكفاءة الإجمالية، وتحجيم الموارد وإيقاف الأحمال الخاملة | بقاء بيئات التطوير والاختبار قيد التشغيل 24x7 وارتفاع الفاتورة 40% |
| **6. الاستدامة (Sustainability)** | تقليل الأثر البيئي واستهلاك الطاقة لأحمال العمل السحابية | تعظيم استغلال الموارد، واعتماد الخدمات المُدارة والمشتركة، واختيار عتاد كفء، وحذف البيانات والسجلات غير الضرورية | الاحتفاظ بالسجلات الخام إلى أجل غير مسمى في التخزين الساخن |

## مبادئ تصميم السحابة الأساسية المختبرة عبر الركائز

- **التصميم مع افتراض حدوث الفشل**: افترض أن الأقراص والمثيلات وAZs ستتعطل، وصمم تجاوز فشل تلقائياً.
- **فصل المكونات (Decouple)**: ضع قوائم انتظار (مثل Amazon SQS) بين الطبقات حتى لا يؤدي بطء عامل خلفي إلى إسقاط الواجهة الأمامية.
- **تطبيق المرونة والتفكير بالتوازي**: توسع أفقياً باستخدام العديد من المثيلات المحجّمة جيداً بدلاً من شراء خادم واحد ضخم.
- **الأتمتة**: انشر عبر البنية التحتية كرمز وخطوط CI/CD بحيث يكون كل تغيير قابلاً للتكرار والعكس.

## إجراء المراجعات عبر أداة AWS Well-Architected Tool المجانية

أداة **AWS Well-Architected Tool** داخل وحدة تحكم AWS **مجانية** وتدعم **عدسات (Lenses)** متخصصة (مثل Serverless أو SaaS أو Generative AI). المراجعة هي نقاش معماري بنّاء وليست تدقيق نجاح أو رسوب؛ إذ تكشف عن **المشكلات عالية المخاطر (HRIs)**، وتوثّق المفاضلات المقصودة بين الركائز، وتتابع التقدم عبر **المعالم (milestones)** المحفوظة.

```text
أهم 3 إصلاحات لمراجعة Well-Architected لتطبيق الحجز:
1. الموثوقية: تفعيل قاعدة بيانات احتياطية متعددة مناطق الإتاحة Multi-AZ وإجراء تمارين استعادة ربع سنوية (المفاضلة: قبول ارتفاع تكلفة قاعدة البيانات)
2. التميز التشغيلي: استبدال تعديلات وحدة التحكم اليدوية بخطوط أنابيب Infrastructure-as-Code خاضعة للمراجعة
3. تحسين التكلفة: إيقاف بيئات التطوير والاختبار تلقائياً خارج ساعات العمل
السباق التالي (الأمن): إيقاف تسجيل دخول المدير المشترك -> حسابات فردية في IAM Identity Center مع MFA
```

## التحقق من مراجعة العيادة قبل ترتيب أولوية أي ملاحظة

تسجّل أداة Well-Architected Tool إجابات المراجعة لحمل عمل مسمى. يمكن لفحص للقراءة فقط أن يؤكد أن فريق العيادة ينظر إلى حمل العمل المقصود ثم يستعرض ملخصات إجابات ركيزة Reliability. تستخدم البيانات التجريبية أدناه معرفاً وهمياً ومخرجات محاكاة محلية. لا تقوم هذه الأوامر بتحديث حمل عمل أو تغيير إجابة أو إنشاء معلم أو إرسال أي طلب إلى AWS. في الحساب الحقيقي، استخدم هوية قراءة فقط معتمدة وتحقق من Region ومالك حمل العمل قبل الاعتماد على النتيجة.

```oca-lab
{
  "id": "clf-l-1-2-wellarchitected-terminal",
  "type": "terminal",
  "title": "فحص مراجعة Well-Architected الخاصة بالعيادة",
  "prompt": "أكد حمل عمل Dental Booking Platform والمالك في us-east-1. ثم اعرض فقط إجابات ركيزة Reliability لعدسة Well-Architected.",
  "trademark": "Illustrative local AWS CLI fixture based on AWS CLI documentation. Amazon Web Services and AWS are trademarks of Amazon.com, Inc. or its affiliates. OpenCert Academy is not affiliated with or endorsed by Amazon Web Services.",
  "promptText": "aws-cloudshell$",
  "hostTitle": "فحص AWS CloudShell للقراءة فقط",
  "envBadge": "بيانات محاكاة محلية",
  "welcome": "لقطة مراجعة العيادة. حمل العمل المتوقع: Dental Booking Platform، المالك Clinic Cloud Team، المنطقة us-east-1. لا يُرسل أي طلب إلى AWS.",
  "helpText": "تؤكد المهمة 1 اسم حمل العمل والمالك ومنطقة النشر. وتقرأ المهمة 2 إجابات Reliability في المراجعة الحالية. لا تنشئ أي من المهمتين معلماً في Well-Architected ولا تحفظ أي تغيير في AWS.",
  "commands": {
    "aws wellarchitected list-answers --region us-west-2 --workload-id a1b2c3d4e5f678901234567890abcdef --lens-alias wellarchitected --pillar-id reliability --query '{WorkloadId:WorkloadId,LensAlias:LensAlias,AnswerSummaries:AnswerSummaries[].{PillarId:PillarId,QuestionId:QuestionId,QuestionTitle:QuestionTitle,IsApplicable:IsApplicable,Risk:Risk}}' --output json": "An error occurred (ResourceNotFoundException) when calling the ListAnswers operation: Workload not found in us-west-2.",
    "aws wellarchitected list-answers --region us-east-1 --workload-id a1b2c3d4e5f678901234567890abcdef --lens-alias wellarchitected --pillar-id security --query '{WorkloadId:WorkloadId,LensAlias:LensAlias,AnswerSummaries:AnswerSummaries[].{PillarId:PillarId,QuestionId:QuestionId,QuestionTitle:QuestionTitle,IsApplicable:IsApplicable,Risk:Risk}}' --output json": "{\n  \"WorkloadId\": \"a1b2c3d4e5f678901234567890abcdef\",\n  \"LensAlias\": \"wellarchitected\",\n  \"AnswerSummaries\": [\n    {\n      \"PillarId\": \"security\",\n      \"QuestionId\": \"clinic-access-review-01\",\n      \"QuestionTitle\": \"Review workload access\",\n      \"IsApplicable\": true,\n      \"Risk\": \"MEDIUM\"\n    }\n  ]\n}"
  },
  "tasks": [
    {
      "id": "verify-clinic-workload",
      "prompt": "المهمة 1: حدّد حمل عمل العيادة. تحقق من أن WorkloadId يطابق المعرف التجريبي وأن WorkloadName هو Dental Booking Platform وأن ReviewOwner هو Clinic Cloud Team وأن AwsRegions يحتوي على us-east-1.",
      "hint": "aws wellarchitected get-workload --region us-east-1 --workload-id a1b2c3d4e5f678901234567890abcdef --query 'Workload.{WorkloadId:WorkloadId,WorkloadName:WorkloadName,ReviewOwner:ReviewOwner,AwsRegions:AwsRegions,Environment:Environment}' --output json",
      "accept": [
        "^aws wellarchitected get-workload --region us-east-1 --workload-id a1b2c3d4e5f678901234567890abcdef --query 'Workload\\.\\{WorkloadId:WorkloadId,WorkloadName:WorkloadName,ReviewOwner:ReviewOwner,AwsRegions:AwsRegions,Environment:Environment\\}' --output json$"
      ],
      "output": "{\n  \"WorkloadId\": \"a1b2c3d4e5f678901234567890abcdef\",\n  \"WorkloadName\": \"Dental Booking Platform\",\n  \"ReviewOwner\": \"Clinic Cloud Team\",\n  \"AwsRegions\": [\n    \"us-east-1\"\n  ],\n  \"Environment\": \"PRODUCTION\"\n}",
      "success": "يطابق اسم حمل العمل والمالك والمعرف والمنطقة تذكرة العيادة. هذا يؤكد أي مراجعة استعلمت عنها، لكنه لا يثبت أن المعمارية تطبق ممارسات الركيزة.",
      "diagnostics": [
        {
          "match": "^aws wellarchitected list-answers",
          "why": "تحقق من اسم حمل العمل ومالك المراجعة أولاً، ثم افحص إجابات الركيزة لهذا المعرف والمنطقة تحديداً."
        },
        {
          "match": "^aws wellarchitected get-workload",
          "why": "احتفظ بمعرف حمل العمل الدقيق ومنطقة us-east-1 وحقول الاستعلام للتحقق من الاسم والمالك والنطاق."
        }
      ]
    },
    {
      "id": "inspect-reliability-answers",
      "prompt": "المهمة 2: بعد التحقق من الهوية، اعرض إجابات عدسة Well-Architected لهذا الحمل لركيزة Reliability وراجع قيم المخاطر المعادة.",
      "hint": "aws wellarchitected list-answers --region us-east-1 --workload-id a1b2c3d4e5f678901234567890abcdef --lens-alias wellarchitected --pillar-id reliability --query '{WorkloadId:WorkloadId,LensAlias:LensAlias,AnswerSummaries:AnswerSummaries[].{PillarId:PillarId,QuestionId:QuestionId,QuestionTitle:QuestionTitle,IsApplicable:IsApplicable,Risk:Risk}}' --output json",
      "accept": [
        "^aws wellarchitected list-answers --region us-east-1 --workload-id a1b2c3d4e5f678901234567890abcdef --lens-alias wellarchitected --pillar-id reliability --query '\\{WorkloadId:WorkloadId,LensAlias:LensAlias,AnswerSummaries:AnswerSummaries\\[\\]\\.\\{PillarId:PillarId,QuestionId:QuestionId,QuestionTitle:QuestionTitle,IsApplicable:IsApplicable,Risk:Risk\\}\\}' --output json$"
      ],
      "output": "{\n  \"WorkloadId\": \"a1b2c3d4e5f678901234567890abcdef\",\n  \"LensAlias\": \"wellarchitected\",\n  \"AnswerSummaries\": [\n    {\n      \"PillarId\": \"reliability\",\n      \"QuestionId\": \"clinic-recovery-review-01\",\n      \"QuestionTitle\": \"Test recovery procedures\",\n      \"IsApplicable\": true,\n      \"Risk\": \"HIGH\"\n    },\n    {\n      \"PillarId\": \"reliability\",\n      \"QuestionId\": \"clinic-change-review-02\",\n      \"QuestionTitle\": \"Manage change automation\",\n      \"IsApplicable\": true,\n      \"Risk\": \"MEDIUM\"\n    }\n  ]\n}",
      "success": "يقتصر الاستعلام على Reliability ويعيد ملخصين محاكيين للإجابات. القيمتان HIGH وMEDIUM هما قيما مخاطر مراجعة وليستا احتمال عطل أو نتائج اختبار. اقرأ الإجابة الأساسية والأدلة الداعمة قبل تحديد أولوية المعالجة.",
      "diagnostics": [
        {
          "match": "^aws wellarchitected list-answers --region us-west-2",
          "why": "معرف حمل العمل ينتمي إلى us-east-1. خطأ ResourceNotFoundException في us-west-2 لا يخبرك شيئاً عن إجابات Reliability المسجلة في المنطقة الصحيحة."
        },
        {
          "match": "^aws wellarchitected list-answers --region us-east-1 --workload-id a1b2c3d4e5f678901234567890abcdef --lens-alias wellarchitected --pillar-id security",
          "why": "Security ركيزة مختلفة. تطلب هذه المهمة أدلة Reliability، لذا استخدم --pillar-id reliability."
        },
        {
          "match": "^aws wellarchitected list-answers",
          "why": "احتفظ بمعرف حمل العمل المتحقق منه والمنطقة والاسم الرسمي لعدسة wellarchitected وركيزة reliability وحقول ملخص الإجابة الخمسة."
        }
      ]
    }
  ]
}
```

يجيب الأمران عن سؤالين مختلفين. يتحقق `get-workload` من سجل حمل العمل، بما في ذلك الاسم ومالك المراجعة وAWS Regions المرتبطة. ويعيد `list-answers` ملخصات لعدسة مختارة مع `PillarId` و`QuestionTitle` ومدى الانطباق وقيمة خطر مثل `HIGH` أو `MEDIUM`. سلاسل `QuestionId` في هذه المخرجات المحاكاة هي معرفات تجريبية وهمية للعيادة وليست معرفات رسمية من AWS. تصنيف `HIGH` هو ملاحظة تستحق التحقيق وليس احتمال تعطل مقاساً، كما أن ملخص الإجابة لا يعادل اختبار استعادة فعلياً. بالنسبة لملاحظة قاعدة البيانات، ما تزال العيادة بحاجة إلى تمرين استعادة مضبوط يسجل زمن الاستعادة ويتحقق من حجوزات نموذجية. حدّد شرط إيقاف ومسار استعادة مختبراً قبل أي تغيير إنتاجي؛ فسجل المراجعة ينظّم العمل لكنه لا يتراجع عن التغييرات المعمارية بدلاً عنك.

## تحويل ملاحظات الركائز الست إلى خطة تغيير مرتبة

ينبغي لفريق العيادة ألا يعامل كل إجابة مراجعة بوصفها مشروعاً بالاستعجال نفسه. يمكن ترتيب العمل حسب الأثر على العملاء، واحتمالية الحدوث، والوقت اللازم لتقليل التعرض للمخاطر، ثم تعيين مالك ودليل لكل بند. في هذه الحادثة، يعالج السبرنت الأول الموثوقية لأن استعادة قاعدة البيانات خلال خمس ساعات تعطّل الحجوزات مباشرة. يختبر الفريق استعادة من نسخة احتياطية حديثة في بيئة معزولة، ويسجل زمن الاستعادة، ويتحقق من وجود حجز نموذجي وسجل التدقيق الخاص به. بعد التأكد من قابلية تكرار إجراء الاستعادة فقط، يجدول تغيير تصميم Multi-AZ؛ فالنسخة الاحتياطية المتزامنة تقلل أثر عطل Availability Zone لكنها لا تغني عن النسخ الاحتياطية واختبار الاستعادة.

الأولوية الثانية هي التميز التشغيلي. يجب نقل تغيير موازن الحمل الذي تسبب في حادثة الساعة 02:00 إلى خط أنابيب بنية تحتية كرمز خاضع للمراجعة. يمكن لبيئة اختبار أو staging التحقق من التغيير قبل الإنتاج، ويجب أن يدعم النشر العودة إلى إصدار سابق معروف. تشمل أدلة القبول نشراً ناجحاً، وتمرين تراجع عن تغيير فاشل، وسجل تدقيق يحدد المراجع والمنفّذ. هذا يقلل التباين اليدوي، لكنه لا يثبت أمان التطبيق أو قدرة قاعدة البيانات على التعافي.

الأولوية الثالثة تبحث في ارتفاع الفاتورة بنسبة 40% رغم ثبات حركة الزيارات. يمكن لـ Cost Explorer مساعدة المالك في تجميع الإنفاق حسب الخدمة أو الحساب أو الوسم. يجب مقارنة الفترات الزمنية نفسها وفحص مثيلات التطوير الخاملة ونمو التخزين ونقل البيانات غير المتوقع قبل تغيير السعة الإنتاجية. قد يكون الهدف تفسير ما لا يقل عن 95% من الإنفاق الشهري حسب المالك والخدمة وإيقاف بيئة تطوير محددة خارج نافذتها المعتمدة. هذا ضابط داخلي للعيادة وليس عتبة يفرضها الإطار.

ما يزال الأمان والاستدامة يحصلان على إجراءات متابعة حتى لو لم يكونا التغيير الإنتاجي الأول. في الأمان، استبدل حساب المدير المشترك بهويات مسماة وMFA وأدوار بأقل صلاحيات، ثم تأكد من أن سجلات CloudTrail تظهر هويات منفصلة عند تنفيذ إجراء إداري تجريبي. في الاستدامة، حدد سياسة احتفاظ للسجلات الخام وتأكد مما إذا كانت الاستعلامات تحتفظ بالبيانات المطلوبة بعد نقل النسخ الأقدم إلى فئة تخزين أقل تكلفة أو انتهاء صلاحيتها. وفي كفاءة الأداء، نفّذ اختبار ضغط لبحث مواعيد نموذجي وقارن التكوين المختار مع هدف زمن الاستجابة، ولا تختر مثيلاً أكبر اعتماداً على المعالج وحده إذا كانت انتظارات قاعدة البيانات أو اعتماد خارجي بطيء هما سبب التأخير.

بالتالي تتكون ورقة المراجعة العملية من ستة صفوف، يحتوي كل صف على وصف المخاطرة والدليل والمالك وتاريخ الاستحقاق وإعادة الاختبار. تسجّل الأداة إجابات الفريق والمعالم، بينما يبقى الفريق مسؤولاً عن إثبات نجاح الحل المقترح. الملاحظة عالية المخاطر دعوة للتحقيق وتحديد الأولويات وليست دليلاً على تعطل الخدمة حالياً. وبالمثل، يجب أن يتضمن قبول أي مفاضلة سبباً وشرطاً لإعادة المراجعة. فقد تقبل العيادة تكلفة أعلى لقاعدة البيانات لتحسين الاستعادة، ثم تعيد تقييم القرار بعد ربعين من نتائج الاستعادة والتوافر المقاسة.

:::predict توقع قبل التحقق: يضيف فريق قاعدة بيانات Multi-AZ standby لتحسين الاستعادة بعد تعطل مثيل أو منطقة، مع قبول مضاعفة التكلفة المقدرة. أي ركيزتين تدخلان في مفاضلة مقصودة، وما أداة وحدة تحكم AWS المجانية التي تتابع هذا القرار والمعالم الناتجة؟
**الموثوقية (Reliability)** (تحققت) مقابل **تحسين التكلفة (Cost Optimization)** (تم التنازل عنها جزئياً)، وتُوثَّق وتُتابَع باستخدام أداة **AWS Well-Architected Tool** المجانية.
:::

:::warning فخاخ شائعة في امتحان Well-Architected
- **وضع التشفير أو IAM تحت الموثوقية**: الهوية والسجلات والتشفير تنتمي إلى **Security**؛ بينما تجاوز الفشل والنسخ الاحتياطي والاستعادة تنتمي إلى **Reliability**.
- **نسيان الاستدامة (Sustainability)**: هي الركيزة السادسة وتظهر كثيراً في أسئلة تعظيم الاستغلال أو حذف البيانات القديمة أو اختيار المثيلات الموفرة للطاقة.
- **الخلط بين كفاءة الأداء وتحسين التكلفة**: اختيار حوسبة أسرع أو أنسب أو serverless لتقليل زمن الاستجابة هو **Performance Efficiency**؛ أما خفض الإنفاق لناتج الأعمال نفسه فهو **Cost Optimization**.
:::

:::exam-lens نقاط مراجعة CLF-C02 Domain 1 (clf-1.2)
- احفظ **الركائز الست** كاملة: **Operational Excellence** و**Security** و**Reliability** و**Performance Efficiency** و**Cost Optimization** و**Sustainability**.
- طابق الممارسات بدقة: العمليات كرمز والتغييرات الصغيرة القابلة للعكس -> **Operational Excellence**؛ تجاوز الفشل المختبر وMulti-AZ -> **Reliability**؛ أقل الصلاحيات والتشفير -> **Security**؛ تعظيم الاستغلال وحذف البيانات غير المستخدمة -> **Sustainability**.
- تذكّر أن **AWS Well-Architected Tool** **مجانية**، وتستخدم **Lenses**، وتحدد المشكلات عالية ومتوسطة المخاطر، وتسجّل المفاضلات والمعالم.
:::

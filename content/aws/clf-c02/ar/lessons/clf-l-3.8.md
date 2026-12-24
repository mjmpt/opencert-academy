---
id: clf-l-3.8
exam: clf-c02
exam_version: "exam guide revision 1.3 (2026-10-29), latest on the revisions page"
objective_ids: [clf-3.8]
lang: ar
title: "خدمات أخرى ضمن النطاق: التراسل وتطبيقات الأعمال وأدوات المطورين وحوسبة المستخدم النهائي وإنترنت الأشياء"
summary: "SQS وSNS وEventBridge لفك الارتباط، وAmazon Connect وAmazon SES لاحتياجات الأعمال، وCodeBuild وCodePipeline وX-Ray للمطورين، وWorkSpaces وAmplify وAWS IoT Core."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/aws-certification/latest/cloud-practitioner-02/cloud-practitioner-02-domain3.html
    title: "CLF-C02 exam guide, Domain 3: Cloud Technology and Services"
    checked: 2026-12-24
    expect: ["amazon workspaces secure browser", "aws codebuild, aws codepipeline, and aws x-ray", "Amazon Simple Queue Service", "Amazon Simple Notification Service", "Amazon EventBridge"]
  - url: https://docs.aws.amazon.com/xray/latest/devguide/xray-sdk-daemon-timeline.html
    title: "X-Ray SDK and Daemon Support timeline (AWS documentation)"
    checked: 2026-12-24
    expect: ["Maintenance mode", "security issues only", "OpenTelemetry"]
  - url: https://docs.aws.amazon.com/AWSSimpleQueueService/latest/SQSDeveloperGuide/welcome.html
    title: "What is Amazon Simple Queue Service? (AWS documentation)"
    checked: 2026-12-24
    expect: ["queue"]
  - url: https://docs.aws.amazon.com/sns/latest/dg/welcome.html
    title: "What is Amazon SNS? (AWS documentation)"
    checked: 2026-12-24
    expect: ["publish"]
  - url: https://docs.aws.amazon.com/connect/latest/adminguide/what-is-amazon-connect.html
    title: "What is Amazon Connect? (AWS documentation)"
    checked: 2026-12-24
    expect: ["contact center"]
  - url: https://docs.aws.amazon.com/ses/latest/dg/Welcome.html
    title: "What is Amazon SES? (AWS documentation)"
    checked: 2026-12-24
    expect: ["email"]
  - url: https://docs.aws.amazon.com/workspaces/latest/adminguide/amazon-workspaces.html
    title: "What is WorkSpaces? (AWS documentation)"
    checked: 2026-12-24
    expect: ["virtual"]
  - url: https://docs.aws.amazon.com/amplify/latest/userguide/welcome.html
    title: "What is AWS Amplify Hosting? (AWS documentation)"
    checked: 2026-12-24
    expect: ["builds, hosts, and scales your web app"]
  - url: https://docs.aws.amazon.com/iot/latest/developerguide/what-is-aws-iot.html
    title: "What is AWS IoT? (AWS documentation)"
    checked: 2026-12-24
    expect: ["devices"]
  - url: https://docs.aws.amazon.com/AWSSimpleQueueService/latest/SQSDeveloperGuide/sqs-resources-required-process-messages.html
    title: "Resources required to process Amazon SQS messages (AWS documentation)"
    checked: 2026-12-24
    expect: ["ApproximateNumberOfMessagesVisible", "approximate"]
  - url: https://docs.aws.amazon.com/eventbridge/latest/userguide/eb-what-is.html
    title: "What is Amazon EventBridge? (AWS documentation)"
    checked: 2026-12-24
    expect: ["event bus", "events"]
  - url: https://docs.aws.amazon.com/AWSSimpleQueueService/latest/SQSDeveloperGuide/FIFO-queues-exactly-once-processing.html
    title: "Amazon SQS FIFO send deduplication (AWS documentation)"
    checked: 2026-12-24
    expect: ["5-minute deduplication interval"]
  - url: https://docs.aws.amazon.com/AWSSimpleQueueService/latest/SQSDeveloperGuide/sqs-visibility-timeout.html
    title: "Amazon SQS visibility timeout (AWS documentation)"
    checked: 2026-12-24
    expect: ["message becomes visible again"]
  - url: https://docs.aws.amazon.com/AWSSimpleQueueService/latest/APIReference/API_GetQueueAttributes.html
    title: "Amazon SQS GetQueueAttributes (AWS documentation)"
    checked: 2026-12-24
    expect: ["at least 1 minute after the producers stop sending messages"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief حزمة عملية لمنصة تجارة إلكترونية
تجمع شركة تجارة إلكترونية خمسة متطلبات عملية في سباق واحد: فك ارتباط واجهة الدفع المتعطلة عن خلفية المستودع البطيئة، واستبدال مقسم الهاتف المكتبي القديم بمركز اتصال سحابي، وإرسال رسائل تأكيد الطلبات بالبريد الإلكتروني بكميات كبيرة، ومنح المتعاقدين في الخارج أسطح مكتب Windows افتراضية آمنة دون شحن أجهزة محمولة، وأتمتة إصدارات CI/CD مع تتبع نداءات الدفع البطيئة. كل متطلب يطابق خدمة AWS مُدارة محددة.
:::

## فك ارتباط التطبيقات الموزعة باستخدام SQS وSNS وEventBridge

تفشل واجهات API المترابطة بإحكام معاً: عندما تتباطأ خلفية المستودع، تنتهي مهلة واجهة الدفع وتضيع الطلبات. يكسر فك الارتباط بالتراسل المُدار سلسلة الفشل هذه:

```oca-walkthrough
{
  "id": "clf-l-3-8-decoupling-flow",
  "mode": "flow",
  "platform": "AWS Application Integration (SQS & SNS)",
  "title": "فك ارتباط طلبات الدفع باستخدام Amazon SQS وتوزيع تنبيهات الشحن عبر Amazon SNS",
  "caption": "تخزن Amazon SQS رسائل الطلبات مؤقتاً حتى لا يتعطل الدفع بسبب بطء المستودع، بينما تدفع Amazon SNS حدث شحن واحد إلى عدة مشتركين في الوقت نفسه.",
  "trademark": "مخطط معماري أصلي من OpenCert Academy مبني على وثائق AWS. Amazon Web Services وAWS علامتان تجاريتان لشركة Amazon.com, Inc. أو إحدى الشركات التابعة لها. OpenCert Academy غير تابعة لـ Amazon Web Services ولا معتمدة منها.",
  "nodes": [
    { "id": "ord", "role": "منتج", "label": "واجهة طلبات الدفع" },
    { "id": "sqs", "role": "قائمة سحب", "label": "Amazon SQS" },
    { "id": "wh", "role": "مستهلك", "label": "عامل المستودع" },
    { "id": "sns", "role": "توزيع نشر واشتراك", "label": "موضوع Amazon SNS" },
    { "id": "sub", "role": "مشتركون", "label": "SES للعميل + التحليلات" }
  ],
  "edges": [
    { "from": "ord", "to": "sqs", "label": "send-message" },
    { "from": "sqs", "to": "wh", "label": "يسحب بسرعته" },
    { "from": "wh", "to": "sns", "label": "publish shipped" },
    { "from": "sns", "to": "sub", "label": "دفع متعدد" }
  ],
  "steps": [
    {
      "label": "1. تخزين الطلبات مؤقتاً بشكل غير متزامن (Amazon SQS)",
      "note": "يضع الدفع كل طلب في Amazon SQS ويؤكد الاستلام. ترتب FIFO الرسائل داخل المجموعة وتزيل تكرار الإرسال في الفترة المهيأة. ومع ذلك يجب أن تجعل المستهلكات تأثيرات الطلب متكررة بأمان.",
      "activeNodes": ["ord", "sqs"],
      "activeEdge": "ord->sqs",
      "states": { "sqs": "طلبات مخزنة بأمان" },
      "badge": "إذا توقف المستودع تنتظر الطلبات بأمان في SQS بدلاً من تعطل الدفع"
    },
    {
      "label": "2. السحب والمعالجة بسرعة مستدامة (عامل المستودع)",
      "note": "يسحب عمال المستودع من SQS ويعالجون الطلبات بسرعتهم ويحذفون كل رسالة مكتملة. لا يُفقد أي طلب حتى أثناء ذروة العروض.",
      "activeNodes": ["sqs", "wh"],
      "activeEdge": "sqs->wh",
      "states": { "wh": "يسحب ويحذف الرسالة" },
      "badge": "SQS قائمة قائمة على السحب؛ وSNS نشر واشتراك قائم على الدفع"
    },
    {
      "label": "3. توزيع أحداث الشحن إلى عدة مستهلكين (Amazon SNS)",
      "note": "عند الشحن ينشر المستودع مرة واحدة إلى موضوع Amazon SNS الذي يدفع في الوقت نفسه إلى مسار بريد Amazon SES وقائمة انتظار تحليلات دون تغيير شيفرة المستودع.",
      "activeNodes": ["wh", "sns", "sub"],
      "activeEdge": "sns->sub",
      "states": { "sns": "نشر واحد إلى عدة أهداف" },
      "badge": "استخدم Amazon EventBridge لتوجيه أحداث مهيكلة بقواعد عبر AWS وSaaS"
    }
  ]
}
```

## مرجع مطابقة الخدمات الكامل لمهمة CLF-C02 3.8

| الفئة | خدمة AWS | المهمة الأساسية وكلمات الامتحان المفتاحية |
|---|---|---|
| **التراسل والتكامل** | **Amazon SQS** | **قائمة انتظار** مُدارة (فك ارتباط بالسحب؛ قوائم **Standard** و**FIFO**) |
| **التراسل والتكامل** | **Amazon SNS** | **نشر واشتراك** وتوزيع دفع إلى المواضيع (SMS وبريد وHTTP وLambda وSQS) |
| **التراسل والتكامل** | **Amazon EventBridge** | **ناقل أحداث** بدون خادم يطابق أحداث AWS والأحداث المخصصة وأحداث **شركاء SaaS** عبر قواعد |
| **تطبيقات الأعمال** | **Amazon Connect** | **مركز اتصال** سحابي بالدفع حسب الاستخدام (صوت ودردشة؛ يتكامل مع Amazon Lex) |
| **تطبيقات الأعمال** | **Amazon SES** | إرسال واستقبال **البريد الإلكتروني** المعاملاتي والتسويقي بكميات كبيرة |
| **CI/CD وتتبع المطورين** | **AWS CodeBuild** | مشغل بناء واختبار بدون خادم (يترجم الشيفرة ويشغل اختبارات الوحدة) |
| **CI/CD وتتبع المطورين** | **AWS CodePipeline** | ينسق مراحل الإصدار من المصدر فالبناء فالاختبار فالنشر |
| **CI/CD وتتبع المطورين** | **AWS CodeDeploy** | يؤتمت نشر التطبيقات إلى EC2 والخوادم المحلية وLambda وECS |
| **CI/CD وتتبع المطورين** | **AWS X-Ray** | **تتبع الطلبات** الموزع لتحديد نداءات الخدمات المصغرة البطيئة أو الفاشلة |
| **حوسبة المستخدم النهائي** | **Amazon WorkSpaces** | أسطح مكتب Windows أو Linux افتراضية مُدارة. يعتمد نقل البيانات على الضوابط المهيأة ومواقع التخزين. |
| **حوسبة المستخدم النهائي** | **Amazon WorkSpaces Secure Browser** | متصفح آمن مُدار للوصول إلى تطبيقات الويب الداخلية وSaaS من أجهزة غير مُدارة |
| **الويب والهواتف وإنترنت الأشياء** | **AWS Amplify** | أدوات لبناء تطبيقات ويب متكاملة واستضافة واجهاتها الأمامية |
| **الويب والهواتف وإنترنت الأشياء** | **AWS AppSync** | واجهات **GraphQL** مُدارة بدون خادم |
| **الويب والهواتف وإنترنت الأشياء** | **AWS IoT Core** | يربط ملايين **أجهزة إنترنت الأشياء** بخدمات AWS بأمان |

للطلب A-1042، يستطيع منتج الدفع استخدام `SendMessage` في SQS لوضع عنصر عمل صغير في قائمة الانتظار. ويعالجه مستهلك المستودع بشكل منفصل. وتمنح قراءة قائمة الانتظار للقراءة فقط أدناه المشغل إشارة تراكم دون إرسال أو استقبال رسالة.

:::predict توقّع قبل التحقق: يحتاج المطورون إلى تتبع **أي خطوة خدمة مصغرة** تسبب 80 في المائة من تأخر الدفع، وإلى توجيه أحداث فشل الدفع من مزود SaaS خارجي إلى معالج AWS Lambda بقواعد مطابقة أنماط. سمِّ خدمتي AWS المحددتين.
**1. AWS X-Ray** (تتبع موزع وخرائط خدمات لتشخيص الطلبات البطيئة). **2. Amazon EventBridge** (ناقل أحداث بدون خادم يوجه أحداث AWS والمخصصة وشركاء SaaS بقواعد).
:::

:::warning فخاخ شائعة في التكامل وأدوات المطورين
- **استخدام SNS عندما يحتاج المستهلك البطيء إلى تخزين مؤقت بالسحب**: تدفع SNS فوراً؛ وتخزن **SQS** الرسائل بأمان حتى يسحبها المستهلك.
- **الخلط بين CodeBuild وCodePipeline وX-Ray**: يترجم **CodeBuild** ويختبر؛ وينسق **CodePipeline** مراحل الإصدار؛ وتتتبع **X-Ray** الطلبات الموزعة الحية.
- **اختيار WorkSpaces الكامل عندما يحتاج المتعاقدون إلى تطبيقات ويب داخلية فقط**: يوفر **Amazon WorkSpaces Secure Browser** متصفحاً مُداراً دون أجهزة سطح مكتب افتراضية كاملة.
:::

:::exam-lens نقاط مراجعة CLF-C02 Domain 3 (clf-3.8)
- افصل **SQS** (قائمة سحب، Standard/FIFO)، و**SNS** (نشر واشتراك وتوزيع دفع)، و**EventBridge** (ناقل أحداث قائم على القواعد يشمل أحداث SaaS).
- طابق بسرعة: **Connect** (مركز اتصال سحابي)، و**SES** (بريد إلكتروني)، و**CodeBuild** (ترجمة واختبار)، و**CodePipeline** (منسق CI/CD)، و**CodeDeploy** (نشر)، و**X-Ray** (تتبع موزع)، و**WorkSpaces / WorkSpaces Secure Browser** (أسطح مكتب افتراضية أو متصفح آمن)، و**Amplify** (استضافة ويب)، و**AppSync** (GraphQL)، و**IoT Core** (الأجهزة المتصلة).
:::

## قراءة صحة قائمة الانتظار دون أخذ رسالة

يرى فريق الدفع تحديثات مستودع متأخرة ويريد معرفة ما إذا كانت قائمة الانتظار تتراكم. يستطيع المشغل فحص سمات قائمة انتظار SQS دون استدعاء `ReceiveMessage`، فلا تصبح أي رسالة غير ظاهرة مؤقتاً ولا يغير أي مستهلك قائمة الانتظار. الرابط والقيم أدناه بيانات تدريب خيالية.

```bash
# Inspect approximate counts only. This does not receive or delete messages.
aws sqs get-queue-attributes \
  --region us-east-1 \
  --queue-url https://sqs.us-east-1.amazonaws.com/111122223333/orders-training \
  --attribute-names ApproximateNumberOfMessages ApproximateNumberOfMessagesNotVisible ApproximateNumberOfMessagesDelayed
```

```json
{
  "Attributes": {
    "ApproximateNumberOfMessages": "42",
    "ApproximateNumberOfMessagesNotVisible": "8",
    "ApproximateNumberOfMessagesDelayed": "3"
  }
}
```

تغطي إزالة تكرار الإرسال في FIFO عمليات الإرسال المتكررة المؤهلة خلال فترة مدتها خمس دقائق. وإذا استقبل عامل طلباً ولم يحذف الرسالة قبل انتهاء مهلة الظهور الخاصة بها، فقد يستقبل الطلب مرة أخرى. استخدم معرف الطلب لإبقاء العملية التجارية متكررة بأمان. وتقول AWS أيضاً إن هذه العدادات التقريبية قد تحتاج إلى دقيقة على الأقل بعد توقف المنتجين قبل الوصول إلى الاتساق.

يشير العدد الظاهر إلى الرسائل المتاحة للاسترجاع؛ ويقارب العدد غير الظاهر الرسائل التي تجري معالجتها حالياً؛ ويشير العدد المؤجل إلى رسائل لم تصبح متاحة بعد بسبب تأخير قائمة الانتظار أو الرسالة. هذه القيم تقريبية صراحة لأن SQS موزعة. وهي مفيدة لاتجاه التراكم وليست دفتر محاسبة دقيقاً ولا دليلاً على بقاء 42 طلباً فريداً. فحص القبول الإيجابي هو أن يرى المشغل قيم السمات ويترك كل الرسائل متاحة لمستهلكيها. والمسار السلبي هو استخدام `receive-message` لمجرد "فحص قائمة الانتظار". تلك قراءة تغير ظهور الرسالة لمهلة الظهور ويمكن أن تتعارض مع عامل إنتاجي حتى لو لم يحذف المتصل الرسالة. لا تنفذ ذلك الإجراء كخطوة فحص.

إذا بقي العدد مرتفعاً عبر ملاحظات متكررة، فافحص صحة المستهلك ومعدل المعالجة، ثم تحقق مما إذا كانت تهيئة قائمة الانتظار الميتة وسياسة إعادة التوجيه تطابقان تصميم الخدمة. قائمة الانتظار الميتة الفارغة لا تثبت اكتمال كل طلب؛ فقد تكون رسالة ظاهرة أو قيد المعالجة أو منتظرة في خدمة لاحقة. أبقِ نوع قائمة الانتظار ودلالات التسليم في الاعتبار. تفضل القوائم القياسية النقل العالي وقد تسلم نسخاً مكررة أو خارج الترتيب. وتدعم قوائم FIFO الترتيب داخل مجموعات الرسائل ودلالات إزالة التكرار، لكن منطق التطبيق ما زال يحتاج إلى معالجة متكررة بأمان. لا تعد بنتائج أعمال تُنفذ مرة واحدة فقط بناءً على نوع قائمة الانتظار وحده.

## اختيار خدمة التكامل من نمط التواصل

| المتطلب | الخدمة | مثال الدليل والحد |
|---|---|---|
| تخزين العمل مؤقتاً حتى يستطيع مستهلك معالجته | **Amazon SQS** | يرسل منتج رسالة إلى قائمة انتظار؛ ويسحب عامل ويعالج. تفصل القائمة توقيت المنتج والمستهلك. |
| دفع إشعار واحد إلى عدة مشتركين | **Amazon SNS** | يرسل ناشر إلى موضوع وتوزع SNS إلى نقاط نهاية مشتركة. ليست قائمة سحب دائمة لتراكم العمال. |
| توجيه أحداث من خدمات AWS والتطبيقات حسب نمط الحدث | **Amazon EventBridge** | يطابق ناقل أحداث سمات الحدث ويوجه الأحداث المطابقة إلى أهداف. ليس مثل قائمة انتظار ترتيب FIFO. |
| التعامل مع تفاعلات مركز الاتصال الواردة والصادرة | **Amazon Connect** | مسارات ووكلاء وقنوات اتصال مركز اتصال مُدارة. ليست بنية توصيل بريد إلكتروني. |
| إرسال بريد التطبيق الإلكتروني | **Amazon SES** | خدمة لإرسال واستقبال البريد الإلكتروني. يجب استيفاء متطلبات الهوية والإرسال قبل التسليم الإنتاجي. |
| بناء تطبيق ويب أو محمول واستضافته ونشره | **AWS Amplify** | أدوات واجهة أمامية وتطبيقات مُدارة. ليست وسيط رسائل عاماً. |
| أتمتة خطوات البناء والإصدار | **AWS CodeBuild / AWS CodePipeline** | تشغل CodeBuild أوامر البناء والاختبار؛ وتنسق CodePipeline سير عمل الإصدار. |
| تتبع الطلبات عبر تطبيق موزع | **AWS X-Ray** | تستقبل خدمة التتبع الطلبات وتعرضها. للأجهزة الجديدة اتبع توصية AWS بـ OpenTelemetry بدلاً من البدء بحزم X-Ray SDK القديمة أو الخادم الخفي. |
| توفير أسطح مكتب افتراضية مُدارة | **Amazon WorkSpaces** | تسلم أسطح مكتب مستضافة سحابياً للمستخدمين. ما زالت متطلبات الحساب والهوية والشبكة ودورة الحياة منطبقة. |
| ربط أجهزة إنترنت الأشياء وإدارتها | **AWS IoT Core** | اتصال الأجهزة وتراسلها لأحمال إنترنت الأشياء. ليست مركز اتصال موجهاً للمستهلك ولا أداة بريد إلكتروني. |

لمسار الدفع، تستطيع واجهة API وضع رسالة طلب في SQS والعودة دون انتظار عامل مستودع بشكل متزامن. ويعالج العامل القائمة بسرعته ويمكنه إرسال حدث اكتمال إلى SNS إذا احتاج مشتركون مستقلون كثيرون إلى التحديث. ويفيد EventBridge عندما يجب مطابقة أحداث من خدمات أو تطبيقات وتوجيهها إلى أهداف مختلفة. يمكن لهذه الأنماط أن تتعايش: فقد يوجه حدث عمل ويتوزع ويوضع في قائمة انتظار لمستهلكين منفصلين. ويعتمد الاختيار على ما إذا كان المتطلب تخزيناً مؤقتاً أو توزيعاً أو توجيهاً بنمط حدث.

يستخدم اختبار القبول لمسار الطلب معرف طلب خيالياً. يؤكد إقرار المنتج، ثم يتحقق من سجل اكتمال المستهلك والنتيجة اللاحقة. وتجعل حالة سلبية العامل غير متاح وتؤكد أن الطلب يبقى في قائمة الانتظار بدلاً من أن يختفي مع الطلب الفاشل. وتنشر حالة سلبية ثانية حدثاً يجب ألا يطابق قاعدة EventBridge وتؤكد ألا يعمل الهدف غير المتصل. هذه اختبارات تصميم في بيئة مضبوطة وليست أوامر تشغيل على حساب إنتاجي.

:::predict اختر عائلة الخدمة
تحتاج خدمة دفع إلى تخزين الطلبات مؤقتاً لعامل قد يكون غير متصل مؤقتاً، ونشر إشعار اكتمال طلب إلى ثلاثة مشتركين مستقلين، وتوجيه أحداث خدمات AWS حسب نمط الحدث. أي ثلاث خدمات تناسب هذه الاحتياجات المنفصلة؟
استخدم Amazon SQS لقائمة عمل دائمة وسحب المستهلك، وAmazon SNS للتوزيع القائم على الموضوع، وAmazon EventBridge لمطابقة نمط الحدث وتوجيهه. قائمة واحدة ليست موضوع التوزيع، وEventBridge ليس قائمة الانتظار المعاملاتية المرتبة للعامل.
:::

:::warning سمات قائمة الانتظار لا تثبت حالة التسليم الدقيقة
عدادات قائمة انتظار SQS تقريبية. وهي إشارات تشغيلية للاتجاهات وليست أعداداً موثوقة لمعاملات الأعمال المكتملة. لا تستهلك الرسائل لفحص التراكم، ولا تستنتج الاكتمال من قائمة فارغة، ولا تفترض أن دلالات قائمة الانتظار تستبدل التكرار الآمن في المستهلك.
:::

:::exam-lens هدف CLF-C02 ‏clf-3.8: تحديد عائلات الخدمات
تخزن SQS العمل مؤقتاً، وتنشر SNS إلى عدة مشتركين، وتطابق EventBridge الأحداث وتوجهها. وتدعم Connect مراكز الاتصال؛ ويدعم SES البريد الإلكتروني. وتدعم CodeBuild وCodePipeline مسارات البناء والتسليم؛ وتساعد X-Ray في تتبع طلبات التطبيقات. وتوفر WorkSpaces أسطح مكتب افتراضية، ويدعم Amplify تطوير التطبيقات واستضافتها، ويربط AWS IoT Core أجهزة إنترنت الأشياء. اختر حسب احتياج التواصل أو التطبيق، ثم تحقق من النتيجة الإيجابية والسلبية المتوقعة دون تعريض رسائل أو بيانات إنتاجية.

### تحقق من مسار أجهزة X-Ray الحالي

تبقى AWS X-Ray خدمة التتبع، لكن حزم X-Ray SDK القديمة والخادم الخفي دخلت وضع الصيانة في 25 فبراير 2026. يقول الجدول الزمني الحالي لـ AWS إن تلك المكونات القديمة تتلقى إصدارات أمنية فقط ولا تتلقى تحسينات ميزات جديدة؛ ولا يدرج تاريخ انتهاء. وتوصي AWS بحلول OpenTelemetry لأجهزة التطبيقات وإرسال الطلبات إلى X-Ray. أبقِ هذه الحقائق منفصلة: اختيار X-Ray كخدمة تستقبل الطلبات وتعرضها لا يعني أن تطبيقاً جديداً يجب أن يبدأ بحزمة SDK القديمة والخادم الخفي. يجب أن تسمي تذكرة التغيير لخدمة جديدة مسار أجهزة OpenTelemetry ووجهة التتبع والمالك الذي يتحقق من خرائط الخدمة. ويجب أن يسجل التطبيق القديم الحالي اعتماده الحالي على الحزمة والخادم الخفي ويخطط لترحيل مدعوم، دون معاملة إشعار تقاعد قديم في تاريخ الوثائق كتاريخ انتهاء معلن حالياً.

:::

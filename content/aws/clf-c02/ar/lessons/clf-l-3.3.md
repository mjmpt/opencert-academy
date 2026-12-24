---
id: clf-l-3.3
exam: clf-c02
exam_version: "exam guide revision 1.3 (2026-10-29), latest on the revisions page"
objective_ids: [clf-3.3]
lang: ar
title: "الحوسبة على AWS: EC2 والحاويات وLambda وAuto Scaling وموازنات الحمل"
summary: "عائلات مثيلات EC2، ومتى نستخدم الحاويات أو serverless، وكيف يعمل Auto Scaling وElastic Load Balancing معاً، وخيارات المنصات الأبسط."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/ec2/latest/instancetypes/instance-types.html
    title: "Amazon EC2 instance types (AWS documentation)"
    checked: 2026-11-24
    expect: ["General purpose", "Compute optimized", "Memory optimized", "Storage optimized", "Accelerated computing"]
  - url: https://docs.aws.amazon.com/lambda/latest/dg/welcome.html
    title: "What is AWS Lambda? (AWS documentation)"
    checked: 2026-11-24
    expect: ["without provisioning or managing servers"]
  - url: https://docs.aws.amazon.com/lambda/latest/dg/configuration-timeout.html
    title: "Configure Lambda Event Function timeout (AWS documentation)"
    checked: 2026-12-23
    expect: ["1,800 seconds (30 minutes)", "5,400 seconds (90 minutes)"]
  - url: https://aws.amazon.com/lambda/pricing/
    title: "AWS Lambda pricing (AWS documentation)"
    checked: 2026-12-23
    expect: ["Provisioned Concurrency Pricing"]
  - url: https://docs.aws.amazon.com/lambda/latest/dg/with-s3.html
    title: "Process Amazon S3 event notifications with Lambda (AWS documentation)"
    checked: 2026-12-23
    expect: ["Amazon S3 invokes your function asynchronously"]
  - url: https://docs.aws.amazon.com/AmazonECS/latest/developerguide/AWS_Fargate.html
    title: "AWS Fargate for Amazon ECS (AWS documentation)"
    checked: 2026-11-24
    expect: ["Fargate"]
  - url: https://docs.aws.amazon.com/autoscaling/ec2/userguide/what-is-amazon-ec2-auto-scaling.html
    title: "What is Amazon EC2 Auto Scaling? (AWS documentation)"
    checked: 2026-11-24
    expect: ["Auto Scaling group"]
  - url: https://docs.aws.amazon.com/elasticloadbalancing/latest/userguide/what-is-load-balancing.html
    title: "What is Elastic Load Balancing? (AWS documentation)"
    checked: 2026-11-24
    expect: ["Application Load Balancer", "Network Load Balancer"]
  - url: https://docs.aws.amazon.com/elasticloadbalancing/latest/application/target-group-health-checks.html
    title: "Health checks for Application Load Balancer target groups (AWS documentation)"
    checked: 2026-12-23
    expect: ["fails open"]
  - url: https://docs.aws.amazon.com/cli/latest/reference/autoscaling/describe-auto-scaling-groups.html
    title: "Inspect an Auto Scaling group (AWS CLI v2)"
    checked: 2026-12-24
    expect: ["--auto-scaling-group-names", "LifecycleState", "DesiredCapacity"]
  - url: https://docs.aws.amazon.com/cli/latest/reference/elbv2/describe-target-health.html
    title: "Inspect Application Load Balancer target health (AWS CLI v2)"
    checked: 2026-12-24
    expect: ["--target-group-arn", "Target.ResponseCodeMismatch"]
  - url: https://docs.aws.amazon.com/elasticbeanstalk/latest/dg/Welcome.html
    title: "What is AWS Elastic Beanstalk? (AWS documentation)"
    checked: 2026-11-24
    expect: ["Elastic Beanstalk"]
  - url: https://docs.aws.amazon.com/aws-certification/latest/cloud-practitioner-02/clf-02-revisions.html
    title: "CLF-C02 exam guide revisions (AWS certification documentation)"
    checked: 2026-12-24
    expect: ["1.3", "October 29, 2026"]
  - url: https://docs.aws.amazon.com/autoscaling/ec2/userguide/autoscaling-load-balancer.html
    title: "Use Elastic Load Balancing with an Auto Scaling group (AWS documentation)"
    checked: 2026-12-24
    expect: ["automatically deregistered", "health checks"]
  - url: https://docs.aws.amazon.com/autoscaling/ec2/userguide/getting-started-elastic-load-balancing.html
    title: "Prepare to attach Elastic Load Balancing (AWS documentation)"
    checked: 2026-12-24
    expect: ["same AWS account, VPC, and Region", "takes care of registering"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
:::brief تحديث حوسبة منصة إعلامية
تتقاعد شركة إعلامية من خوادم قديمة تشغّل ثلاثة أحمال عمل مختلفة: واجهة ويب يتضاعف زوارها ثلاث مرات وقت الغداء ويهبط قرب الصفر ليلاً، ودفعة تحويل فيديو ليلية مكثفة على المعالج لمدة ساعتين، ونص قصير يصغّر صور المحررين المرفوعة بضع مئات المرات يومياً. مطابقة كل حمل مع عائلة **Amazon EC2** المناسبة أو **Auto Scaling + Elastic Load Balancing** أو **Containers/Fargate** أو **AWS Lambda** تزيل التنبيهات الليلية والإنفاق الخامل.
:::

## كيف يعمل Elastic Load Balancing وEC2 Auto Scaling وLambda معاً

```oca-walkthrough
{
  "id": "clf-l-3-3-compute-flow",
  "mode": "flow",
  "platform": "AWS Elastic & Serverless Compute",
  "title": "اقتران Application Load Balancer مع EC2 Auto Scaling وAWS Lambda المدفوع بالأحداث",
  "caption": "موقع إعلامي توضيحي. يفحص Application Load Balancer أهداف الويب، وتحافظ مجموعة Auto Scaling على السعة، وتشغّل عمليات الرفع إلى S3 دالة Lambda Event Function.",
  "trademark": "Original OpenCert Academy architectural diagram based on AWS documentation. Amazon Web Services and AWS are trademarks of Amazon.com, Inc. or its affiliates. OpenCert Academy is not affiliated with or endorsed by Amazon Web Services.",
  "nodes": [
    { "id": "alb", "role": "Layer 7 HTTP/HTTPS", "label": "Application Load Balancer" },
    { "id": "asg", "role": "Min 2 / Max 10", "label": "EC2 Auto Scaling (Multi-AZ)" },
    { "id": "s3", "role": "مشغل الأحداث", "label": "حاوية رفع S3" },
    { "id": "lam", "role": "On-demand Event Function", "label": "AWS Lambda Resize" }
  ],
  "edges": [
    { "from": "alb", "to": "asg", "label": "أهداف مسجلة" },
    { "from": "asg", "to": "s3", "label": "يرفع المحرر صورة" },
    { "from": "s3", "to": "lam", "label": "استدعاء بالحدث" }
  ],
  "steps": [
    {
      "label": "1. توجيه حركة HTTP عبر الأهداف السليمة (Elastic Load Balancing)",
      "note": "يوجّه Application Load Balancer طلبات HTTP حسب المضيف أو المسار. وإذا فشلت كل الأهداف المسجلة في فحوصات الصحة عبر المناطق المفعلة، قد يعمل الموازن بوضع fail open ويوجه إليها.",
      "activeNodes": ["alb"],
      "states": { "alb": "فحوصات الصحة نشطة" },
      "badge": "ELB يوزّع الحركة؛ وAuto Scaling يغيّر عدد المثيلات"
    },
    {
      "label": "2. التوسع وقت الغداء والشفاء التلقائي (EC2 Auto Scaling)",
      "note": "تُطلق المجموعة المثيلات عبر منطقتي AZ بحد أدنى 2 وحد أقصى 10 وهدف CPU منفصل عند 50%. تستطيع فحوصات الصحة استبدال المثيلات غير السليمة.",
      "activeNodes": ["alb", "asg"],
      "activeEdge": "alb->asg",
      "states": { "asg": "2 -> 8 -> 2 مثيلات" },
      "badge": "تحقق من أن المثيل البديل يصبح سليماً"
    },
    {
      "label": "3. تصغير الصورة بعد الرفع إلى S3 (AWS Lambda)",
      "note": "يستدعي إشعار الرفع دالة Lambda Event Function عند الطلب بحد أقصى للمهلة يبلغ 30 دقيقة، بتسعير حسب الطلب والمدة.",
      "activeNodes": ["s3", "lam"],
      "activeEdge": "s3->lam",
      "states": { "lam": "الدفع لكل طلب ومللي ثانية" },
      "badge": "تعمل مهمة تحويل الفيديو ذات الساعتين كدفعة منفصلة"
    }
  ]
}
```

## اختيار عائلة مثيلات EC2 المناسبة

| عائلة EC2 | نقاط القوة العتادية | أحمال عمل CLF-C02 الكلاسيكية |
|---|---|---|
| **General purpose** | توازن بين المعالج والذاكرة والشبكة | خوادم الويب، قواعد البيانات الصغيرة، التطوير والاختبار |
| **Compute optimized** | معالجات عالية الأداء | المعالجة الدفعية، **تحويل الفيديو**، خوادم الألعاب، النمذجة العلمية |
| **Memory optimized** | نسبة ذاكرة ضخمة مقارنة بالمعالج | قواعد البيانات في الذاكرة، تحليلات البيانات الضخمة الفورية |
| **Storage optimized** | سرعة قراءة وكتابة محلية NVMe/SSD IOPS عالية | مستودعات البيانات، معالجة السجلات، قواعد البيانات المحلية المكثفة |
| **Accelerated computing** | **وحدات GPU** ومسرّعات مخصصة | تدريب واستدلال تعلم الآلة، التصيير ثلاثي الأبعاد |

## الحاويات وserverless والمنصات المُدارة المبسطة

| الخدمة | ما الذي تفعله | من يدير الخوادم الأساسية؟ |
|---|---|---|
| **Amazon ECS** | منسّق الحاويات الأصلي في AWS | العميل (على EC2) أو AWS (على **Fargate**) |
| **Amazon EKS** | مستوى تحكم **Kubernetes** المُدار | العميل (على EC2) أو AWS (على **Fargate**) |
| **AWS Fargate** | **محرك حوسبة serverless** للحاويات على ECS وEKS (وليس منسّقاً منفصلاً) | **AWS** (تحدد CPU وRAM للمهمة فقط) |
| **Amazon ECR** | سجل صور حاويات خاص ومُدار | **AWS** |
| **AWS Lambda** | دوال serverless مدفوعة بالأحداث حتى 30 دقيقة لكل استدعاء عند الطلب | تدير AWS البنية التحتية للطلب |
| **AWS Elastic Beanstalk** | منصة PaaS مُدارة توفّر EC2 وELB وAuto Scaling تلقائياً مع إبقاء الموارد مرئية | تؤتمت AWS التنسيق مع إبقاء الموارد قابلة للفحص |
| **Amazon Lightsail** | خوادم افتراضية بحزم شهرية ثابتة ومتوقعة | المواقع البسيطة والتطبيقات الصغيرة |
| **AWS Batch** | جدولة حوسبة دفعية ديناميكية مُدارة على نطاق واسع | توفّر AWS السعة وتوسعها لكل مهمة دفعية |

## فحص سعة الويب وصحة الأهداف بشكل منفصل

تضم بيئة اختبار فريق الإعلام بالفعل مجموعة Auto Scaling تسمى `web-asg`. استخدم حساب التدريب المؤكد وRegion `eu-west-1` لكلا الاستعلامين. يعرض الأمر الأول إعدادات السعة وحالات دورة حياة المثيلات ومجموعات الأهداف المرفقة، بينما يستخدم الأمر الثاني ARN المتوقع للمجموعة للتحقق مما إذا كان موازن الحمل يستطيع استخدام كل مثيل. استبدل اسم المجموعة وARN مجموعة الأهداف فقط عند فحص بيئة اختبار معتمدة.

```bash
aws autoscaling describe-auto-scaling-groups \
  --region eu-west-1 --auto-scaling-group-names web-asg \
  --query 'AutoScalingGroups[0].{Desired:DesiredCapacity,Min:MinSize,Max:MaxSize,Instances:Instances[].{Id:InstanceId,Lifecycle:LifecycleState},TargetGroups:TargetGroupARNs}' \
  --output json

aws elbv2 describe-target-health \
  --region eu-west-1 \
  --target-group-arn arn:aws:elasticloadbalancing:eu-west-1:111122223333:targetgroup/web-tg/0123456789abcdef \
  --query 'TargetHealthDescriptions[].{Id:Target.Id,State:TargetHealth.State,Reason:TargetHealth.Reason}' \
  --output json
```

تتوقع التذكرة سعة مطلوبة قدرها 2، وحد أدنى 2، وحد أقصى 10. افترض أن القراءة الأولى تُظهر مثيلين بحالة `InService`، بينما تُظهر القراءة الثانية أحدهما بحالة `healthy` مع سبب null والآخر بحالة `unhealthy` مع السبب `Target.ResponseCodeMismatch`. عندئذ يفشل فحص الجاهزية؛ ويجب مراجعة مسار فحص الصحة واستجابة HTTP الخاصة بالتطبيق قبل اعتماد الإطلاق. وإذا أعادت القراءة الأولى نتيجة null فتحقق من الحساب وRegion والاسم قبل البحث عن مجموعات غير ذات صلة. وعندما تفشل كل الأهداف المسجلة في فحوصات الصحة قد يعمل الموازن بوضع fail open، لذا استخدم فحص طلب تطبيقي منفصل للتحقق من تجربة المستخدم الفعلية.

مع تفعيل فحوصات صحة Elastic Load Balancing، يستطيع Auto Scaling استخدام صحة موازن الحمل إلى جانب فحوصات EC2 الافتراضية. تستخدم بيئة الاختبار فترة سماح قدرها 600 ثانية لمنح التطبيقات وقتاً للتهيئة قبل أن تعتمد المجموعة فشل الصحة لاستبدال المثيل. اختر القيمة بناءً على زمن التهيئة المقاس؛ وتذكر أن فترة السماح لا تجعل موازن الحمل يوجّه الحركة إلى هدف لم يجتز فحوصاته الأولية بعد.

## ضبط مهلة الدالة لوظيفة الصور

يحدد [دليل مهل AWS Lambda](https://docs.aws.amazon.com/lambda/latest/dg/configuration-timeout.html) الحد الأقصى لاستدعاء Event Function عند الطلب بـ 1,800 ثانية (30 دقيقة). تختلف المهلة المضبوطة عن الحد الأقصى؛ لذا اختر المهلة بعد اختبار الملفات النموذجية وأكبر المدخلات المتوقعة، واترك هامشاً لقراءة S3 البطيئة أو الصور الكبيرة، وراقب مقاييس الأخطاء والمدة بعد النشر. قد يملك المستدعي المتزامن مهلة استجابة أقصر خاصة به، وتمديد مهلة الدالة لا يمدد اتصالاً علوياً. يستخدم سيناريو الصور إشعارات S3 غير المتزامنة حتى لا ينتظر رافع الصورة انتهاء التصغير.

توثّق AWS استثناء يصل إلى 5,400 ثانية (90 دقيقة) للاستدعاءات غير المتزامنة وتعيينات مصادر الأحداث المؤهلة على Lambda Managed Instances. يستثني الحد الأطول تعيينات Amazon MQ وAmazon DocumentDB، وتبقى الاستدعاءات المتزامنة خاضعة لحد 30 دقيقة. غير أن مهمة تحويل الفيديو ذات الساعتين تتجاوز الحدين معاً، لذا يُعد **AWS Batch** الأنسب لها عندما تكون مدخلاتها دائمة ويمكن جدولة معالجتها منفصلة عن معالج الصور.

تستخدم دالة الصور في هذا المثال حوسبة عادية عند الطلب؛ وتسهم أعداد الطلبات ومدة الحوسبة في التكلفة، بينما تحاسب Provisioned Concurrency برسوم منفصلة طالما كانت مفعلة. ويمكن لموارد أخرى مثل S3 أن تفرض رسوماً بصرف النظر عن عدد مرات تشغيل الدالة، لذا اجمع كامل المسار عند مقارنة التكلفة مع الخادم القديم. واكتب الصور المصغرة إلى حاوية وجهة منفصلة أو استخدم تصفية بادئة لتجنب الحلقات التكرارية كما يوضح [دليل إشعارات S3 في AWS](https://docs.aws.amazon.com/lambda/latest/dg/with-s3.html).

:::predict توقع قبل التحقق: يريد فريق تشغيل خدمات مصغرة محزومة بالحاويات باستخدام **Amazon ECS** دون توفير أو تحديث مضيفات EC2 الأساسية. أي محرك حوسبة في AWS ينبغي ربطه بـ ECS؟
**AWS Fargate.** وهو **محرك الحوسبة serverless** للحاويات على **Amazon ECS** و**Amazon EKS**.
:::

:::warning فخاخ شائعة في امتحان الحوسبة
- **وضع تحويل الفيديو ذي الساعتين داخل استدعاء Event Function واحد**: استخدم مهمة دفعية أو قسّم العمل إلى وحدات أقصر قابلة للاستئناف.
- **الخلط بين Auto Scaling وElastic Load Balancing**: **Auto Scaling** يضيف ويزيل ويستبدل المثيلات؛ و**ELB** يوزّع الحركة على المثيلات السليمة.
- **تسمية Fargate منسّقاً**: **ECS** و**EKS** هما المنسّقان؛ و**Fargate** محرك حوسبة serverless يشغّل حاوياتهما دون EC2.
:::

:::exam-lens نقاط مراجعة CLF-C02 Domain 3 (clf-3.3)
- طابق **عائلات EC2 الخمس**: General purpose وCompute optimized وMemory optimized وStorage optimized وAccelerated computing.
- ميّز بين **ECS** و**EKS** و**Fargate** و**ECR** و**Lambda**.
- افصل **Application Load Balancer** (L7) عن **Network Load Balancer** (L4) و**Gateway Load Balancer**، إضافة إلى **Elastic Beanstalk** و**Lightsail** و**AWS Batch**.
:::

## التحقق من اختيار الحوسبة بفحص قبول صغير

بالنسبة لواجهة المنصة الإعلامية، يمثل Application Load Balancer نقطة دخول الطلبات بينما تتولى مجموعة Auto Scaling سعة EC2. تستطيع المجموعة إطلاق المثيلات وتسجيلها عبر منطقتي AZ المختارتين، واستبدال أي مثيل بعد إبلاغ فحوصات الصحة عن مشكلة، وتعديل السعة بين الحد الأدنى والأقصى. لا ينشئ ALB سعة EC2 بمفرده، كما لا توجّه مجموعة Auto Scaling طلبات HTTP حسب المضيف أو المسار. يوفّر قالب الإطلاق تكوين المثيل، بينما تسجّل مجموعة الأهداف الوجهة التي يرسل إليها المستمع الطلبات.

قبل النشر في بيئة الاختبار، تأكد من أن مجموعة الأهداف ومجموعة Auto Scaling تستخدمان الحساب والـ VPC وRegion نفسها. تحقق من إشارة المستمع إلى مجموعة الأهداف ومن سماح مجموعة أمان المثيل بمنافذ المستمع وفحص الصحة القادمة من موازن الحمل. صحة حالة EC2 لا تساوي صحة هدف التطبيق. التقط حالة تسجيل الهدف وصحته بعد وصول المثيل إلى `InService`؛ وإذا بقي غير سليم فافحص بدء تشغيل التطبيق ومسار فحص الصحة قبل توسيع وصول الشبكة. وتُعد فترة السماح البالغة 600 ثانية قيمة خاصة بالسيناريو وليست توصية عامة.

يمثل العدد المطلوب 2 سعة أولية فقط وليس سياسة توسع CPU تلقائية. يمنع الحد الأدنى التقلص دون خط الأساس، ويقيّد الحد الأقصى النمو. وللاستجابة لطلب الغداء، يجب على المالك ضبط واختبار سياسة توسع منفصلة بإشارة وسلوك تهدئة مناسبين؛ فدون سياسة لن يدفع ضبط الحد الأقصى عند 10 المجموعة للتوسع إلى 8. عند ارتفاع الطلب وقت الغداء تحقق من عدد المثيلات والأهداف السليمة معاً، وفي الليل تأكد من أن التقلص لا يزيل جميع السعة العاملة.

تحويل الفيديو الذي يستغرق ساعتين هو حمل عمل دفعي له بداية وسجل اكتمال محددان. لا يستطيع استدعاء Lambda عادي عند الطلب العمل لساعتين لأن حده الأقصى 1,800 ثانية (30 دقيقة). وحتى مع الاستثناء الموثق على AWS Lambda Managed Instances الذي يسمح بـ 5,400 ثانية (90 دقيقة) للاستدعاءات غير المتزامنة وتعيينات مصادر الأحداث المؤهلة باستثناء Amazon MQ وDocumentDB، تظل 90 دقيقة أقصر من مهمة الساعتين. لذلك يلائم AWS Batch هذه المهمة المفاهيمية لأنه يدير جدولة الحوسبة الدفعية بدلاً من إبقاء دالة أحداث مفتوحة.

لبضع مئات من عمليات رفع الصور المتفرقة خلال اليوم، يمكن لحدث S3 استدعاء Lambda عند الطلب دون الحاجة إلى خادم EC2 يستعلم باستمرار. افصل حاوية الرفع عن حاوية المخرجات أو طبّق تصفية بادئة حتى لا تستدعي كتابات الدالة نفسها مرة أخرى. وحدّد المهلة بناءً على أكبر الملفات الواقعية والقراءات البطيئة، واستخدم تسمية مخرجات قابلة للتكرار (idempotent) ومعالجة مناسبة لإعادة المحاولة عند الأخطاء العابرة.

يمكن للمشغل التحقق من التكوين بأوامر `describe` للقراءة فقط قبل اعتماد أي تغيير: افحص السعة المطلوبة والدنيا والقصوى ومجموعات الأهداف المرفقة وحالات المثيلات، وافحص صحة أهداف ALB وأكواد السبب، وافحص مهلة وذاكرة دالة الصور ثم قارنها بمقاييس المدة والأخطاء. الفحص الأخضر للتكوين لا يثبت نجاح الرفع الفعلي، لذا استخدم صورة اختبار واحدة غير ضارة وتحقق من الكائن الناتج مرة واحدة فقط مع فصل أدلة مهمة التحويل ذات الساعتين.

يركز التمييز في الامتحان على المسؤولية والملاءمة لا على بناء أسطول إنتاجي كامل. تمنحك EC2 تحكماً في الآلة الافتراضية وتلزمك بإدارة نظام الضيف والتطبيق. تحزم الحاويات التطبيق وينسق ECS أو EKS المهام أو البودات، ويوفر Fargate حوسبة حاويات serverless لا تنسيقاً. تشغّل Lambda الشيفرة استجابة للأحداث دون إدارة خوادم. يؤتمت Elastic Beanstalk نشر منصة شائعة مع إظهار الموارد الأساسية، ويقدم Lightsail خادماً افتراضياً مبسطاً بباقة ثابتة، ويجدول AWS Batch الأعمال الدفعية. اختر الخيار الأبسط الذي يلائم زمن التشغيل ونمط الأحداث واحتياجات التحكم ووقت الخمول المتوقع.

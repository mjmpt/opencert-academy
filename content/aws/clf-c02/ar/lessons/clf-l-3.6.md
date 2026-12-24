---
id: clf-l-3.6
exam: clf-c02
exam_version: "exam guide revision 1.3 (2026-10-29), latest on the revisions page"
objective_ids: [clf-3.6]
lang: ar
title: "التخزين على AWS: فئات تخزين S3 وEBS وEFS وFSx والنسخ الاحتياطي"
summary: "تخزين الكائنات والكتل والملفات، وكيف توازن فئات تخزين S3 وقواعد دورة الحياة بين التكلفة وسرعة الوصول، وخيارات التخزين الهجين والنسخ الاحتياطي."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/AmazonS3/latest/userguide/storage-class-intro.html
    title: "Understanding and managing Amazon S3 storage classes (AWS documentation)"
    checked: 2026-11-24
    expect: ["S3 Standard", "S3 Intelligent-Tiering", "S3 Glacier Deep Archive", "S3 One Zone-IA"]
  - url: https://docs.aws.amazon.com/AmazonS3/latest/userguide/object-lifecycle-mgmt.html
    title: "Managing the lifecycle of objects (AWS documentation)"
    checked: 2026-11-24
    expect: ["lifecycle"]
  - url: https://docs.aws.amazon.com/ebs/latest/userguide/what-is-ebs.html
    title: "What is Amazon EBS? (AWS documentation)"
    checked: 2026-11-24
    expect: ["block storage"]
  - url: https://docs.aws.amazon.com/ebs/latest/userguide/ebs-multi-az-volumes.html
    title: "Amazon EBS Multi-AZ volumes (AWS documentation)"
    checked: 2026-12-23
    expect: ["synchronously replicates", "standby replica"]
  - url: https://docs.aws.amazon.com/efs/latest/ug/whatisefs.html
    title: "What is Amazon Elastic File System? (AWS documentation)"
    checked: 2026-11-24
    expect: ["file system"]
  - url: https://docs.aws.amazon.com/fsx/latest/WindowsGuide/what-is.html
    title: "What is Amazon FSx for Windows File Server? (AWS documentation)"
    checked: 2026-11-24
    expect: ["Windows File Server"]
  - url: https://docs.aws.amazon.com/aws-backup/latest/devguide/whatisbackup.html
    title: "What is AWS Backup? (AWS documentation)"
    checked: 2026-11-24
    expect: ["centralize"]
  - url: https://docs.aws.amazon.com/filegateway/latest/files3/what-is-file-s3.html
    title: "What is Amazon S3 File Gateway? (AWS documentation)"
    checked: 2026-11-24
    expect: ["Storage Gateway"]
  - url: https://docs.aws.amazon.com/cli/latest/reference/s3api/get-bucket-versioning.html
    title: "get-bucket-versioning (AWS CLI Command Reference)"
    checked: 2026-12-24
    expect: ["Returns the versioning state of a bucket"]
  - url: https://docs.aws.amazon.com/cli/latest/reference/s3api/get-bucket-lifecycle-configuration.html
    title: "get-bucket-lifecycle-configuration (AWS CLI Command Reference)"
    checked: 2026-12-24
    expect: ["Returns the lifecycle configuration information set on the bucket"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief خطة خروج تخزين مكتب محاماة واحتفاظ لعشر سنوات
يحتاج مكتب محاماة يغلق غرفة خوادمه إلى أربعة أنماط تخزين مع نسخ احتياطي مركزي: (1) عقود قانونية ممسوحة تُفتح كثيراً لمدة 30 يوماً، ونادراً في الأشهر من 2 إلى 12، وتُؤرشف لمدة 10 سنوات، (2) قرص تخزين دائم منخفض الاستجابة لقاعدة بيانات مستندات على EC2، (3) مشاركات Windows مشتركة تحافظ على أذونات SMB الخاصة بـ Active Directory، و(4) تخزين مؤقت محلي للفروع عبر وصلات WAN بطيئة. مطابقة خدمات الكائنات والكتل والملفات والهجين والنسخ الاحتياطي تحافظ على متانة التخزين واقتصاده.
:::

## تخزين الكائنات والكتل والملفات على AWS

| فئة التخزين | خدمة AWS | البروتوكول أو الارتباط | الاستمرارية ونطاق المناطق المتعددة | ملاءمتها لمكتب المحاماة |
|---|---|---|---|---|
| **الكائنات** | **Amazon S3** | واجهة HTTPS API (حاويات مسطحة ومفاتيح كائنات) | متانة عالية جداً عبر مناطق توافر متعددة (باستثناء فئات المنطقة الواحدة) | العقود الممسوحة والنسخ الاحتياطية وبحيرات البيانات والمواقع الثابتة |
| **الكتل (دائم)** | **Amazon EBS** | وحدة تخزين بمنطقة توافر واحدة تُرفق بـ EC2 في المنطقة نفسها | يبقى عبر إيقاف وتشغيل EC2. ويمكن نسخ اللقطات إلى Region أخرى. | قرص قاعدة بيانات المستندات على EC2 (وحدة `gp3` SSD) |
| **الكتل (مؤقت)** | **EC2 Instance Store** | NVMe أو SSD مرفق مادياً بالمضيف | **مؤقت**: تُفقد البيانات عند الإيقاف أو الإنهاء | مساحة عمل مؤقتة وذاكرات مؤقتة يمكن التخلص منها فقط |
| **الملفات (Linux NFS)** | **Amazon EFS** | نظام ملفات **NFS** مرن وبدون خادم | تُربط به عدة مثيلات Linux في الوقت نفسه عبر مناطق توافر متعددة | محتوى الويب والتطبيقات المشترك على Linux |
| **الملفات (Windows والمتخصصة)** | **Amazon FSx** | **FSx for Windows File Server (SMB + AD)** وFSx for Lustre (HPC) وNetApp ONTAP وOpenZFS | أنظمة ملفات مُدارة متعددة المناطق | مشاركات Windows التي تحافظ على أذونات AD NTFS الأصلية |
| **التخزين المؤقت الهجين** | **AWS Storage Gateway** | تعرض **Amazon S3 File Gateway** حاويات S3 كمشاركات SMB أو NFS محلية مع ذاكرة مؤقتة للملفات الساخنة | تربط المكاتب المحلية بـ S3 | الفروع عبر وصلات بطيئة |
| **النسخ الاحتياطي المركزي** | **AWS Backup** | **خطط نسخ احتياطي** وخزائن موحدة تعمل بالوسوم عبر EBS وEFS وFSx وRDS وDynamoDB وS3 | نقاط استعادة آلية عبر المناطق والحسابات | سياسة نسخ احتياطي يومية على الوسم `backup=daily` |

عند تقييم التبديل عند الفشل، ميّز بين EBS أحادي المنطقة و[وحدات تخزين EBS متعددة المناطق](https://docs.aws.amazon.com/ebs/latest/userguide/ebs-multi-az-volumes.html). تنسخ وحدات gp3 وio2 المدعومة متعددة المناطق البيانات تزامنياً إلى نسخة استعداد في منطقة توافر ثانية داخل Region نفسها. ولا تستطيع نسخة الاستعداد خدمة القراءات أو الكتابات قبل التبديل عند الفشل. وللتطبيق الذي يحتاج إلى عملاء Linux كثيرين عبر مناطق مختلفة يستخدمون الملفات نفسها في الوقت نفسه، قيّم Amazon EFS الإقليمي كنظام ملفات مشترك.

## اختيار فئة تخزين Amazon S3 المناسبة

| فئة تخزين S3 | نمط الوصول | سرعة الاسترجاع | التمييز الأساسي في الامتحان |
|---|---|---|---|
| **S3 Standard** | بيانات نشطة يُوصل إليها كثيراً | أجزاء من الثانية (دون رسوم استرجاع) | الافتراضي للمسح الساخن (الأيام 0 إلى 30) |
| **S3 Intelligent-Tiering** | أنماط وصول **غير معروفة أو متغيرة** | أجزاء من الثانية (تنقل الطبقات تلقائياً) | رسوم مراقبة صغيرة؛ بلا رسوم استرجاع؛ يحسّن التكلفة تلقائياً |
| **S3 Standard-IA** | وصول غير متكرر مع حاجة فورية | أجزاء من الثانية (رسوم استرجاع لكل GB) | بيانات غير متكررة عبر مناطق متعددة (الأيام 30 إلى 365) |
| **S3 One Zone-IA** | بيانات غير متكررة **يمكن إعادة إنشائها** | أجزاء من الثانية | تُخزن في **منطقة توافر واحدة فقط** (تكلفة أقل، وتُفقد عند فشل المنطقة) |
| **S3 Express One Zone** | بيانات ساخنة منخفضة الاستجابة للغاية في منطقة واحدة | أجزاء أحادية من الثانية | أعلى فئات S3 أداءً |
| **S3 Glacier Instant Retrieval** | أرشيف يُقرأ نحو مرة كل ربع سنة مع حاجة **فورية** | أجزاء من الثانية | تكلفة تخزين أرشيفية مع استرجاع فوري |
| **S3 Glacier Flexible Retrieval** | أرشيف يُقرأ نادراً | **دقائق إلى ساعات** | أرشيف متوازن منخفض التكلفة |
| **S3 Glacier Deep Archive** | امتثال طويل الأمد من 7 إلى 10 سنوات | **ساعات** (عادة 12 ساعة في الوضع القياسي) | **أقل فئات تخزين S3 تكلفة** |

## أتمتة تقادم العقود بقواعد S3 Lifecycle

تغيّر قواعد **S3 Lifecycle** فئات التخزين أو تجعل الكائنات مؤهلة للانتهاء بناءً على المرشح المعين وعمر الكائن. يحدد هذا المثال التدريبي توقيت الانتقال لبادئة `scans/`. اتفق مع مالك السجلات على حدث بدء الاحتفاظ ومتطلبات الإفراج قبل إضافة أي انتهاء صلاحية. وللحماية المطلوبة من الحذف، قيّم الاحتفاظ على مستوى الإصدار أو الاحتجاز القانوني باستخدام [S3 Object Lock](https://docs.aws.amazon.com/AmazonS3/latest/userguide/object-lock.html).

```json
{
  "Rules": [
    {
      "ID": "contracts-storage-tiers",
      "Filter": { "Prefix": "scans/" },
      "Status": "Enabled",
      "Transitions": [
        { "Days": 30,  "StorageClass": "STANDARD_IA" },
        { "Days": 365, "StorageClass": "DEEP_ARCHIVE" }
      ]
    }
  ]
}
```

```bash
aws s3api get-bucket-versioning \
  --bucket oca-training-archive-example \
  --query '{Status:Status}' \
  --region eu-west-1 \
  --output json
```

## قراءة ضوابط التخزين دون تغيير الحاوية

تحتاج تذكرة السجلات القانونية إلى دليل على تهيئة الإصدارات وقواعد دورة الحياة، لكن يجب أن تبدأ المراجعة بطلبات للقراءة فقط. يستخدم التمرين المحلي التالي المكون من خطوتين أوامر AWS CLI v2 التي تسترجع الحالة. اسم الحاوية والمخرجات بيانات تدريبية محاكاة وليست حاوية عميل حقيقية. تسأل القراءة الأولى ما إذا كانت الإصدارات مفعّلة. وتقرأ الثانية معرف قاعدة دورة الحياة وحالتها وبادئتها وتفاصيل انتقالها فقط حتى تستطيع الفرق مقارنة القاعدة المهيأة مع تذكرة الاحتفاظ.

```oca-lab
{
  "id": "clf-l-3-6-s3-retention-readonly-terminal",
  "type": "terminal",
  "title": "فحص أدلة الإصدارات ودورة الحياة",
  "prompt": "تحقق من حالة الإصدارات في حاوية الأرشيف التدريبية، ثم افحص انتقال دورة الحياة الخاص بها. لا تكتب أو تحذف أو تغير تهيئة الحاوية.",
  "trademark": "بيانات AWS CLI محلية توضيحية مبنية على وثائق AWS CLI. Amazon Web Services وAWS علامتان تجاريتان لشركة Amazon.com, Inc. أو إحدى الشركات التابعة لها. OpenCert Academy غير تابعة لـ Amazon Web Services ولا معتمدة منها.",
  "promptText": "aws-cloudshell$",
  "hostTitle": "فحص تخزين للقراءة فقط في AWS CloudShell",
  "envBadge": "بيانات محلية محاكاة",
  "welcome": "بيانات أرشيف تدريبية. الحاوية: oca-training-archive-example. لا يرسل هذا المحاكاة أي طلب AWS ولا يغير حالة أي حاوية.",
  "helpText": "المرحلة 1 تقرأ الإصدارات. المرحلة 2 تقرأ قواعد دورة الحياة. قاعدة الانتقال ليست دليلاً على نجاح نسخة احتياطية أو استعادة.",
  "tasks": [
    {
      "id": "read-versioning-state",
      "prompt": "المرحلة 1: استرجع حقل Status للإصدارات للحاوية التدريبية المحددة.",
      "hint": "aws s3api get-bucket-versioning --bucket oca-training-archive-example --query '{Status:Status}' --region eu-west-1 --output json",
      "accept": [
        "^aws s3api get-bucket-versioning --bucket oca-training-archive-example --query '\\{Status:Status\\}' --region eu-west-1 --output json$"
      ],
      "output": "{\n  \"Status\": \"Enabled\"\n}",
      "success": "الإصدارات مفعّلة في الاستجابة المحاكاة. قد يحافظ ذلك على إصدارات الكائنات الأقدم بعد الكتابة فوقها، لكنه لا يثبت أن استعادة جرى اختبارها أو أن نسخة احتياطية منفصلة موجودة.",
      "diagnostics": [
        {
          "match": "^aws s3api put-bucket-versioning",
          "why": "تطلب هذه التذكرة أدلة للقراءة فقط. لا تغيّر تهيئة الإصدارات للحاوية."
        },
        {
          "match": "^aws s3api get-bucket-versioning",
          "why": "أبقِ الحاوية التدريبية المحددة وإسقاط الحالة وRegion كما في التلميح."
        },
        {
          "match": "^aws s3api get-bucket-lifecycle-configuration",
          "why": "الإصدارات هي المرحلة الأولى النشطة. اقرأ حالتها قبل فحص قاعدة دورة الحياة."
        }
      ]
    },
    {
      "id": "read-lifecycle-rule",
      "prompt": "المرحلة 2: بعد التحقق من الإصدارات، اعرض معرف قاعدة دورة الحياة المهيأة وحالتها وبادئتها وانتقالها للحاوية نفسها.",
      "hint": "aws s3api get-bucket-lifecycle-configuration --bucket oca-training-archive-example --query 'Rules[].{Id:ID,State:Status,Prefix:Filter.Prefix,Transitions:Transitions}' --region eu-west-1 --output json",
      "accept": [
        "^aws s3api get-bucket-lifecycle-configuration --bucket oca-training-archive-example --query 'Rules\\[\\]\\.\\{Id:ID,State:Status,Prefix:Filter\\.Prefix,Transitions:Transitions\\}' --region eu-west-1 --output json$"
      ],
      "output": "[\n  {\n    \"Id\": \"archive-compliance-logs\",\n    \"State\": \"Enabled\",\n    \"Prefix\": \"logs/\",\n    \"Transitions\": [\n      {\n        \"Days\": 90,\n        \"StorageClass\": \"GLACIER\"\n      }\n    ]\n  }\n]",
      "success": "تنطبق القاعدة المحاكاة على البادئة logs/ وتنقل الكائنات المطابقة بعد 90 يوماً. تأكد من أن البادئة والتوقيت يطابقان سياسة الاحتفاظ المعتمدة قبل أي تغيير.",
      "diagnostics": [
        {
          "match": "^aws s3api get-bucket-versioning",
          "why": "اكتملت قراءة الإصدارات. تابع قراءة دورة الحياة للحاوية التدريبية نفسها."
        },
        {
          "match": "^aws s3api put-bucket-lifecycle-configuration",
          "why": "هذا التمرين فحص وليس تعديل تهيئة. استخدم عملية get لقراءة القاعدة الحالية."
        },
        {
          "match": "^aws s3api get-bucket-lifecycle-configuration",
          "why": "أبقِ الحاوية المحددة وإسقاط البادئة وتنسيق المخرجات لتتمكن من مقارنة القاعدة بالتذكرة."
        }
      ]
    }
  ]
}
```

الانتقال المفعّل إلى `GLACIER` ليس مثل مهمة نسخ احتياطي مكتملة. تدير دورة الحياة انتقالات فئة تخزين الكائنات وإجراءات انتهاء الصلاحية. وتدير AWS Backup خطط النسخ الاحتياطي ونقاط الاستعادة للموارد المدعومة. يمكن أن تحتفظ الإصدارات بنسخ سابقة من الكائن عند الكتابة فوق مفتاح، لكن على المسؤولين مع ذلك فهم الاحتفاظ بالإصدارات والأذونات وإجراءات دورة الحياة. يجب أن يختار تمرين الاستعادة نقطة استعادة معتمدة، ويستعيد إلى موقع معزول، ويتحقق من الكائن المتوقع وضوابط الوصول، ويسجل المدة التي استغرقتها. ولا ينبغي أن يكتب التمرين فوق حاوية العقود الحية كاختبار.

بالنسبة للمكتب، اربط المتطلب القانوني الأصلي بالفئة وتوقع الاسترجاع قبل تحسين السعر. قد تبدأ عمليات المسح التي تُفتح كثيراً في S3 Standard. وإذا أصبح الوصول غير مؤكد، يمكن النظر في S3 Intelligent-Tiering مع خيارات المراقبة وطبقات الأرشيف الخاصة به. ولا ينبغي وضع مستند مطلوب خلال ثوانٍ في فئة يستغرق استرجاعها دقائق أو ساعات. قد يكون سعر التخزين الأقل إجابة خاطئة عندما يكون لطلب قانوني موعد استرجاع قصير. تناسب One Zone-IA فقط البيانات القابلة لإعادة الإنشاء عندما يكون خطر المنطقة الواحدة مقبولاً، لا النسخة الوحيدة المحفوظة من عقد موقّع.

يحتاج مثال دورة الحياة أيضاً إلى فحص سياسة. ينقل المثال الكائنات تحت `logs/` بعد 90 يوماً، ولا يعبر عن قاعدة احتفاظ بالعقود لعشر سنوات. يجب أن تستهدف قاعدة الانتقال الإنتاجية البادئة أو الوسوم الصحيحة وأن تستخدم الجدول الزمني المعتمد بدقة. قبل تفعيل انتهاء الصلاحية، تأكد من الاحتجازات القانونية ومتطلبات الاحتفاظ مع مالك السجلات. وفي حاوية بإصدارات، راجع كيف يتفاعل انتهاء صلاحية الإصدار الحالي مع الاحتفاظ بالإصدارات غير الحالية حتى لا يبقى إصدار أقدم إلى ما لا نهاية أو يختفي قبل الموعد المقصود. وثّق من وافق على القاعدة ومتى يجب أن يحدث الانتقال وكيف ستتحقق الفرق من عينة مستعادة بعد التغيير.

أخيراً، طابق واجهة التخزين مع طريقة استخدام العملاء للبيانات. EBS تخزين كتلي يرتبط بالحوسبة لوحدة قاعدة بيانات، وليس مشاركة Windows مشتركة. ويوفر EFS نظام NFS مشتركاً لعملاء Linux. ويقدم FSx for Windows File Server بروتوكول SMB وتكامل Active Directory حيث تهم أذونات Windows والمشاركات المألوفة. وS3 واجهة كائنات وليس قرص POSIX مركّباً افتراضياً. ويمكن لـ Storage Gateway تخزين ملفات مدعومة بـ S3 مؤقتاً لفرع، لكن على الفريق اختبار سلوك انقطاع WAN وسعة الذاكرة المؤقتة. وتوحّد AWS Backup خطط النسخ الاحتياطي المدعومة، ومع ذلك يلزم مراجعة دعم الخدمات والاحتفاظ وضوابط الخزائن وأذونات الاستعادة.

:::predict توقّع قبل التحقق: يحتاج فريق إلى نظام ملفات مشترك تُركّبه 15 مثيلة **Windows** في الوقت نفسه باستخدام **SMB** وأذونات **Active Directory**، ويحتاج أيضاً إلى فئة تخزين S3 لبيانات **أنماط وصولها غير متوقعة إطلاقاً**. سمِّ خدمتي AWS المحددتين.
**1. Amazon FSx for Windows File Server** (مشاركات SMB مُدارة مع تكامل أصلي مع Active Directory؛ **Amazon EFS** لنظام Linux وNFS فقط). **2. Amazon S3 Intelligent-Tiering** (ينقل الكائنات تلقائياً بين طبقات الوصول مع تغير أنماط الوصول).
:::

:::warning فخاخ شائعة في امتحان تخزين AWS
- **تخزين بيانات دائمة على EC2 Instance Store**: مخزن المثيل مؤقت ويختفي عند إيقاف المثيل أو إنهائه؛ استخدم **Amazon EBS** لأقراص الكتل الدائمة.
- **اختيار EFS لمشاركات Windows SMB**: يتحدث EFS بروتوكول NFS لأنظمة Linux؛ استخدم **Amazon FSx for Windows File Server** لمشاركات Windows SMB وAD.
- **وضع بيانات لا يمكن تعويضها في S3 One Zone-IA**: تقيم One Zone-IA في منطقة توافر واحدة؛ استخدمها فقط للبيانات سهلة إعادة الإنشاء مثل الصور المصغرة.
- **توقع قراءات بأجزاء من الثانية من Glacier Deep Archive**: يستغرق Deep Archive ساعات للاستعادة؛ اختر **S3 Glacier Instant Retrieval** عندما يجب قراءة الكائنات المؤرشفة فوراً.
:::

:::exam-lens نقاط مراجعة CLF-C02 Domain 3 (clf-3.6)
- ميّز بين تخزين كائنات S3، وتخزين الكتل الدائم EBS، والتخزين المؤقت EC2 Instance Store، وأنظمة الملفات المشتركة مثل Amazon EFS وAmazon FSx for Windows File Server.
- أتقن **فئات تخزين S3**: **Intelligent-Tiering** (وصول غير معروف أو متغير)، و**One Zone-IA** (قابلة لإعادة الإنشاء)، و**Glacier Instant** (أرشيف بأجزاء من الثانية)، و**Glacier Flexible** (دقائق إلى ساعات)، و**Glacier Deep Archive** (أقل تكلفة، ساعات).
- اعرف **S3 Lifecycle** (انتقالات وانتهاء صلاحية)، و**AWS Storage Gateway / S3 File Gateway** (ذاكرة محلية هجينة إلى S3)، و**AWS Backup** (خطط نسخ احتياطي مركزية عبر الخدمات).
:::

---
id: clf-l-2.3
exam: clf-c02
exam_version: "exam guide revision 1.3 (2026-10-29), latest on the revisions page"
objective_ids: [clf-2.3]
lang: ar
title: "إدارة الوصول: مستخدمو وأدوار وسياسات IAM والمستخدم الجذر وIAM Identity Center"
summary: "من يستطيع فعل ماذا داخل حساب AWS، ولماذا يبقى المستخدم الجذر مقفلاً، وكيف تعمل السياسات والأدوار وأقل الصلاحيات، وأين يلائم IAM Identity Center وSecrets Manager."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/IAM/latest/UserGuide/best-practices.html
    title: "Security best practices in IAM (AWS documentation)"
    checked: 2026-11-24
    expect: ["temporary credentials", "least-privilege", "MFA"]
  - url: https://docs.aws.amazon.com/IAM/latest/UserGuide/id_root-user.html
    title: "AWS account root user (AWS documentation)"
    checked: 2026-11-24
    expect: ["root user"]
  - url: https://docs.aws.amazon.com/singlesignon/latest/userguide/what-is.html
    title: "What is IAM Identity Center? (AWS documentation)"
    checked: 2026-11-24
    expect: ["IAM Identity Center"]
  - url: https://docs.aws.amazon.com/secretsmanager/latest/userguide/intro.html
    title: "What is AWS Secrets Manager? (AWS documentation)"
    checked: 2026-11-24
    expect: ["rotate"]
  - url: https://docs.aws.amazon.com/IAM/latest/UserGuide/reference_policies_evaluation-logic.html
    title: "IAM policy evaluation logic"
    checked: 2026-12-23
    expect: ["explicit deny", "identity-based policies"]
  - url: https://docs.aws.amazon.com/AmazonS3/latest/userguide/example-policies-s3.html
    title: "Identity-based policy examples for Amazon S3"
    checked: 2026-12-23
    expect: ["s3:getobject", "s3:putobject", "s3:listbucket"]
  - url: https://docs.aws.amazon.com/IAM/latest/UserGuide/id_credentials_getting-report.html
    title: "Generate credential reports for your AWS account"
    checked: 2026-12-23
    expect: ["credential report", "generated within the past four hours"]
  - url: https://docs.aws.amazon.com/cli/latest/reference/iam/get-credential-report.html
    title: "AWS CLI command reference: get-credential-report"
    checked: 2026-12-23
    expect: ["base64-encoded", "generatedtime"]
  - url: https://docs.aws.amazon.com/singlesignon/latest/userguide/revoke-user-permissions.html
    title: "Revoke user access in IAM Identity Center"
    checked: 2026-12-23
    expect: ["permission set assignments", "revoke user access"]
  - url: https://docs.aws.amazon.com/secretsmanager/latest/userguide/rotating-secrets.html
    title: "Rotate AWS Secrets Manager secrets"
    checked: 2026-12-23
    expect: ["automatic rotation", "rotation by lambda function"]
  - url: https://docs.aws.amazon.com/IAM/latest/UserGuide/access_policies_identity-vs-resource.html
    title: "Identity-based policies and resource-based policies"
    checked: 2026-12-24
    expect: ["Identity-based policies are attached", "Resource-based policies are attached", "both accounts"]
  - url: https://docs.aws.amazon.com/IAM/latest/UserGuide/reference_policies_evaluation-logic_policy-eval-basics.html
    title: "Policy evaluation for requests within a single account"
    checked: 2026-12-24
    expect: ["explicit deny in any", "same account"]
  - url: https://docs.aws.amazon.com/aws-certification/latest/cloud-practitioner-02/clf-02-revisions.html
    title: "CLF-C02 exam guide revisions"
    checked: 2026-12-24
    expect: ["1.3", "October 29, 2026"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
:::brief إصلاح الوصول قبل التدقيق
أنشأت وكالة تسويق حسابها على AWS قبل عامين باستخدام بريد المؤسِّس الإلكتروني، وما زال الجميع يتشاركون كلمة مرور **المستخدم الجذر (root user)**. كما يستخدم نص تقارير ليلي مفتاح وصول ثابتاً منسوخاً في مستند مشترك، ولا يزال متعاقد سابق يعرف بيانات الدخول. لإحكام الوصول قبل مراجعة العميل الشهر المقبل، يجب تأمين المستخدم الجذر، ونقل الموظفين إلى **AWS IAM Identity Center**، واستبدال المفاتيح الثابتة بـ **IAM Roles (بيانات اعتماد مؤقتة)**، وحفظ بيانات الاعتماد المتبقية داخل **AWS Secrets Manager**.
:::

## اللبنات الأساسية لـ AWS IAM وحماية المستخدم الجذر

- **المستخدم الجذر لحساب AWS (Root User)**: هو الهوية التي أُنشئت مع الحساب، ولا يأتي وصوله من سياسات المستخدمين أو الأدوار. احمِ بيانات اعتماد الجذر وافرض MFA عند تسجيل الدخول واحصره في المهام التي تتطلبه فقط. تستطيع AWS Organizations إدارة وصول الجذر للحسابات الأعضاء مركزياً.
- **IAM Identity Center** (موصى به للقوى العاملة البشرية): يمنح الموظفين تسجيل دخول موحداً (SSO) عبر عدة حسابات AWS باستخدام موفّر الهوية الخاص بك (مثل Microsoft Entra ID أو Okta) و**permission sets** تحدد الوصول عبر أدوار حساب AWS. عند إنهاء خدمة موظف، أزل التعيينات واتبع إجراء إلغاء الجلسات إذا لزم إنهاء الوصول قبل انتهاء الجلسة.
- **IAM Roles** (موصى به لأحمال العمل والوصول عبر الحسابات): تصدر **بيانات اعتماد مؤقتة** تلقائياً لمثيلات EC2 ودوال Lambda والمستخدمين الفيدراليين، مما يلغي مفاتيح الوصول طويلة الأمد على الخوادم أو داخل الشيفرة.
- **مستخدمو ومجموعات IAM**: هويات طويلة الأمد داخل حساب واحد؛ اسند السياسات إلى **IAM Groups** بدلاً من إسنادها مباشرة إلى الأفراد، وتجنب إنشاء مستخدمي IAM متى أمكن استخدام الاتحاد أو الأدوار.
- **سياسات IAM**: مستندات JSON تصف الطلبات المسموح بها أو المرفوضة. تحدد العبارة `Effect` و`Action` و`Resource` و`Condition`. يبدأ الوصول برفض ضمني، ويمكن للسماح المنطبق منح الوصول ضمن الحدود ذات الصلة، بينما يتغلب أي رفض صريح مطابق على أي سماح.
- **AWS Secrets Manager مقابل Systems Manager Parameter Store**: يخزن **Secrets Manager** الأسرار مثل بيانات اعتماد قواعد البيانات ويدعم تدويرها؛ أما **Parameter Store** فيخزن قيم تكوين التطبيق والأسرار الأبسط.

## مختبر تفاعلي: تطبيق تقييم أقل الصلاحيات في AWS IAM

بدّل القواعد الخاصة بالدور `reporting_lambda_role`. ابدأ بوجود قاعدة سماح قديمة مفعلة لحذف كائن الحملة. يجب أن ينتهي التمرين بقدرة الدور على قراءة كائن الإدخال المعروف وكتابة كائن الإخراج المعروف، مع عدم قدرته على حذف الإدخال أو سرد محتويات الحاوية المصدرية. يختبر هذا المختبر العبارات المتطابقة على دور واحد فقط، ولا يقيّم الشروط أو حدود الصلاحيات أو سياسات المؤسسة أو سياسات الحاويات.

```oca-lab
{
  "id": "clf-l-2-3-iam-policy",
  "type": "policy",
  "title": "تقييم أقل الصلاحيات والرفض الصريح في AWS IAM",
  "prompt": "فعّل أقل القواعد اللازمة لكي يتمكن دور Lambda من قراءة campaigns/q4.csv وكتابة reports/q4.csv دون حذف الإدخال أو سرد الحاوية المصدرية.",
  "trademark": "Simulated AWS IAM policy exercise. Amazon Web Services and AWS are trademarks of Amazon.com, Inc. or its affiliates. OpenCert Academy is not affiliated with or endorsed by Amazon Web Services.",
  "rules": [
    {
      "id": "iam-lambda-read-campaign",
      "effect": "ALLOW",
      "subject": "reporting_lambda_role",
      "action": "s3:GetObject",
      "resource": "arn:aws:s3:::agency-campaign-data/campaigns/q4.csv",
      "enabled": true
    },
    {
      "id": "iam-lambda-write-reports",
      "effect": "ALLOW",
      "subject": "reporting_lambda_role",
      "action": "s3:PutObject",
      "resource": "arn:aws:s3:::agency-reports/reports/q4.csv",
      "enabled": false
    },
    {
      "id": "iam-lambda-broad-delete-legacy",
      "effect": "ALLOW",
      "subject": "reporting_lambda_role",
      "action": "s3:DeleteObject",
      "resource": "arn:aws:s3:::agency-campaign-data/campaigns/q4.csv",
      "enabled": true
    },
    {
      "id": "iam-explicit-deny-delete-campaign",
      "effect": "DENY",
      "subject": "reporting_lambda_role",
      "action": "s3:DeleteObject",
      "resource": "arn:aws:s3:::agency-campaign-data/campaigns/q4.csv",
      "enabled": false
    }
  ],
  "requests": [
    {
      "label": "يقرأ دور Lambda من agency-campaign-data",
      "subject": "reporting_lambda_role",
      "action": "s3:GetObject",
      "resource": "arn:aws:s3:::agency-campaign-data/campaigns/q4.csv",
      "expect": "ALLOW",
      "explain": "السماح الصريح يمنح صلاحية القراءة لكائن الحملة في الحاوية المصدرية."
    },
    {
      "label": "يكتب دور Lambda إلى agency-reports",
      "subject": "reporting_lambda_role",
      "action": "s3:PutObject",
      "resource": "arn:aws:s3:::agency-reports/reports/q4.csv",
      "expect": "ALLOW",
      "explain": "فعّل iam-lambda-write-reports ليتمكن الدور من كتابة التقارير المنجزة."
    },
    {
      "label": "يحاول دور Lambda تنفيذ s3:DeleteObject على agency-campaign-data",
      "subject": "reporting_lambda_role",
      "action": "s3:DeleteObject",
      "resource": "arn:aws:s3:::agency-campaign-data/campaigns/q4.csv",
      "expect": "DENY",
      "explain": "فعّل iam-explicit-deny-delete-campaign (أو عطّل السماح القديم): الرفض الصريح يتغلب دائماً على أي سماح."
    },
    {
      "label": "يحاول دور Lambda سرد محتويات الحاوية المصدرية",
      "subject": "reporting_lambda_role",
      "action": "s3:ListBucket",
      "resource": "arn:aws:s3:::agency-campaign-data",
      "expect": "DENY",
      "explain": "يقرأ العامل مفتاحاً معروفاً، ولا توجد أي قاعدة تمنح إجراء ListBucket على مستوى الحاوية."
    }
  ]
}
```

## كتابة سياسة هوية S3 محدودة النطاق

استعن بأمثلة AWS [لسياسات الهوية في Amazon S3](https://docs.aws.amazon.com/AmazonS3/latest/userguide/example-policies-s3.html) لتحديد نوع المورد لكل إجراء. يمنح مثال المورّد صلاحيات على مستوى الحاوية وعلى مستوى الكائن معاً. في تذكرة التقارير هذه، تستقبل دالة Lambda مفتاحي الكائنين من تكوين المهمة ولا تتصفح أياً من الحاويتين؛ لذا امنح الدور وصولاً إلى الكائنين المحددين وتجاهل إجراءات الحاوية. يفترض هذا المثال الحساب نفسه وأسماء حاويات نموذجية وكائنات عادية لا تتطلب صلاحيات KMS إضافية.

```json
{
  "Version": "2012-10-17",
  "Statement": [
    {
      "Effect": "Allow",
      "Action": "s3:GetObject",
      "Resource": "arn:aws:s3:::agency-campaign-data/campaigns/q4.csv"
    },
    {
      "Effect": "Allow",
      "Action": "s3:PutObject",
      "Resource": "arn:aws:s3:::agency-reports/reports/q4.csv"
    }
  ]
}
```

أرفق هذه الصلاحيات بدور التنفيذ. وبشكل منفصل، تسمح سياسة الثقة الخاصة بالدور لخدمة Lambda بانتحاله. تجيب علاقة الثقة عن "من يمكنه الحصول على بيانات اعتماد الدور"، بينما تجيب سياسة الصلاحيات عن "ماذا يستطيع الدور فعله بها". أزل منح الحذف القديم إذا لم يعد مطلوباً. وأثناء المرحلة الانتقالية، يتغلب رفض صريح محدود لطلب `s3:DeleteObject` على كائن الإدخال على أي سماح مطابق. اختبر محاولات سرد محتويات الحاوية أو قراءة كائن غير ذي صلة لكي يثبت النشر أن الوصول الممنوح ضيق ومحدود فعلاً.

## التعامل المنفصل مع وصول الموظفين والجلسات النشطة

امنح المحللين والمشغلين مجموعات صلاحيات مختلفة بناءً على مهام تذاكرهم. فقد يطّلع محلل التقارير على التقارير دون أن يكون له أي دور في نشر دالة Lambda. فعند مغادرة متعاقد، أزل التعيينات التي تسمح له بانتحال الأدوار. وفي الحوادث النشطة، اتبع [إجراء إلغاء الجلسات النشطة](https://docs.aws.amazon.com/singlesignon/latest/userguide/revoke-user-permissions.html) في IAM Identity Center؛ إذ إن تعطيل الهوية لدى موفّر الهوية لا يلغي فوراً صلاحيات جلسات أدوار AWS الصادرة بالفعل. تحقق من عدم قدرة المتعاقد على الحصول على جلسة جديدة ومن معالجة الجلسات النشطة المتأثرة.

لا يمكن لمطور أن يصبح المستخدم الجذر للحساب عبر سياسة هوية تمنح إجراء دخول وهمياً. الحل الصحيح لإساءة استخدام الجذر الروتيني هو نقل العمل إلى أدوار مخصصة وحماية دخول الجذر واسترداده، مع إبقاء نشاط CloudTrail قابلاً للنسب إلى هوية محددة. ويملك فريق حساب AWS إجراء استرداد الجذر، بينما يجب أن ينفّذ الإداريون العاديون أعمالهم عبر هوياتهم الخاصة.

## تدقيق بيانات اعتماد الحساب باستخدام IAM Credential Report

بعد ترحيل نص التقارير، اتبع [إجراء تقرير بيانات الاعتماد](https://docs.aws.amazon.com/IAM/latest/UserGuide/id_credentials_getting-report.html) في AWS للتحقق من حالة مستخدمي ومفاتيح IAM القديمة. اطلب من مشغل مخوّل إنشاء التقرير إذا لم يوجد تقرير حديث، ثم استرجع التقرير الموجود باستخدام `GetCredentialReport` من دليل تدقيق معتمد.

```bash
aws iam get-credential-report --query Content --output text | base64 --decode > credential-report.csv
```

يعيد `get-credential-report` محتوى CSV مرمزاً بـ Base64 يشمل حالة كلمة المرور وMFA وأول مفتاحي وصول لكل مستخدم IAM. قد تعيد AWS استخدام تقرير أُنشئ خلال الساعات الأربع الماضية، لذا قارن وقت الإنشاء بوقت تغيير بيانات الاعتماد قبل اعتباره دليلاً. وللجرد خارج تقرير بيانات الاعتماد، افحص بيانات الاعتماد الخاصة بالخدمات ومفاتيح الوصول بشكل منفصل، وراجع تعيينات وجلسات IAM Identity Center بشكل مستقل عن تقرير بيانات اعتماد الحساب.

إذا كان لا بد من بقاء كلمة مرور، حدّد الخدمة التي تستخدمها ومن يملك صلاحية قراءتها أو تدويرها. يمكن للتطبيق استردادها من Secrets Manager عبر دور مع تهيئة آلية تدوير مدعومة والتحقق من إعادة اتصال التطبيق بعد التدوير.

:::predict توقع قبل التحقق: ينتمي مستخدم IAM إلى مجموعتين. المجموعة A ترفق سياسة فيها `Allow s3:*` على كل الحاويات، والمجموعة B ترفق سياسة فيها `Deny s3:DeleteObject` على `arn:aws:s3:::agency-campaign-data/*`. هل يستطيع المستخدم حذف كائنات في `agency-campaign-data`؟
**لا.** في منطق تقييم سياسات AWS IAM، **الرفض الصريح يتغلب دائماً على أي سماح صريح** بغض النظر عن السياسة أو المجموعة التي منحت السماح.
:::

:::warning فخاخ شائعة في امتحان IAM
- **وضع مفاتيح الوصول على EC2 أو داخل الشيفرة**: أرفق **IAM Role** لتوفر AWS بيانات اعتماد مؤقتة قصيرة الأمد تلقائياً.
- **إنشاء مستخدمي IAM مكررين في كل حساب لكل موظف**: استخدم **AWS IAM Identity Center** لتسجيل دخول موحد مركزي عبر الحسابات.
- **الخلط بين Secrets Manager وKMS**: يدير **AWS KMS** مفاتيح التشفير، بينما يخزن **AWS Secrets Manager** الأسرار ويدعم تدوير بيانات الاعتماد.
:::

:::exam-lens نقاط مراجعة CLF-C02 Domain 2 (clf-2.3)
- أقفل **المستخدم الجذر** (MFA مفعّل، صفر مفاتيح وصول، لمهام الجذر الحصرية فقط).
- فضّل **بيانات الاعتماد المؤقتة** (**IAM Roles** لـ EC2 وLambda والوصول عبر الحسابات؛ و**IAM Identity Center** لـ SSO للقوى العاملة البشرية).
- احفظ ترتيب تقييم السياسات: **رفض ضمني افتراضي -> سماح صريح -> رفض صريح يفوز دائماً**.
- اختر **AWS Secrets Manager** عند ذكر تخزين بيانات اعتماد قواعد البيانات أو مفاتيح API و**تدويرها تلقائياً**.
:::

## مقارنة سياسات الهوية وسياسات الموارد وسياسات ثقة الدور

تُرفق سياسة الهوية بمستخدم أو مجموعة أو دور IAM وتصف ما قد يطلبه. أما سياسة المورد فتُرفق بالمورد نفسه مثل حاوية S3 وتصف أي هوية يمكنها استخدامه ولأي إجراءات. كما يمتلك دور IAM سياسة ثقة تحدد الهوية المخوّلة باستدعاء `sts:AssumeRole`.

```json
{
  "Version": "2012-10-17",
  "Statement": [
    {
      "Sid": "DenyRequestsWithoutTLS",
      "Effect": "Deny",
      "Principal": "*",
      "Action": "s3:*",
      "Resource": [
        "arn:aws:s3:::agency-campaign-data",
        "arn:aws:s3:::agency-campaign-data/*"
      ],
      "Condition": { "Bool": { "aws:SecureTransport": "false" } }
    },
    {
      "Sid": "AllowReportRoleReadInput",
      "Effect": "Allow",
      "Principal": { "AWS": "arn:aws:iam::111122223333:role/reporting_lambda_role" },
      "Action": "s3:GetObject",
      "Resource": "arn:aws:s3:::agency-campaign-data/campaigns/q4.csv"
    }
  ]
}
```

في التصميم عبر الحسابات، يجب أن يأذن حساب الهوية لهويته وأن يأذن حساب المورد لها في سياسة المورد، ويجب فحص الجانبين معاً. وفي جميع الحالات يتغلب الرفض الصريح المطابق على أي سماح.

سياسة الثقة التمثيلية لهذه الدالة تسمّي فقط جهة خدمة Lambda ولا تحتوي على أي مفاتيح وصول أو كلمات مرور:

```json
{
  "Version": "2012-10-17",
  "Statement": [
    {
      "Effect": "Allow",
      "Principal": { "Service": "lambda.amazonaws.com" },
      "Action": "sts:AssumeRole"
    }
  ]
}
```

تبقى سياسة صلاحيات الدور هي سياسة الهوية المنفصلة ذات الكائنين الموضحة سابقاً. تجيب عبارة الثقة عن "من يمكنه الحصول على هذا الدور"، بينما تجيب عبارتا `s3:GetObject` و`s3:PutObject` عن "ماذا يستطيع الدور فعله بعد انتحاله". ينبغي لمالك النشر التحقق من دور التنفيذ المهيأ للدالة وجهة الثقة قبل مراجعة صلاحيات S3؛ فالدور الذي لا يمكن انتحاله يفشل قبل أن تصبح صلاحيات S3 ذات أثر.

أثناء الفحص للقراءة فقط، راجع الدور وسياساته المدارة والمضمنة وسياسة المورد بشكل مستقل، وقارن الإجراءات وARNs بدقة: `s3:ListBucket` ينطبق على ARN الحاوية، بينما `s3:GetObject` و`s3:PutObject` و`s3:DeleteObject` تنطبق على ARNs الكائنات. قد تُحلّل السياسة كـ JSON صحيح تماماً ومع ذلك تكون واسعة أكثر من اللازم أو تشير إلى ARN خاطئ.

بالنسبة للموظفين البشريين، تسند مجموعات صلاحيات IAM Identity Center الوصول إلى حسابات AWS عبر الأدوار وتدعم الاتحاد المركزي. ومجموعة الصلاحيات ليست هي نفسها دور تنفيذ حمل العمل: استخدم وظيفة الشخص لاختيار مجموعة الصلاحيات، واستخدم دور حمل العمل لخدمات مثل EC2 أو Lambda التي تحتاج إلى بيانات اعتماد مؤقتة. وعند مغادرة متعاقد، أزل التعيينات وعالج الجلسات النشطة بالفعل عبر إجراء الإلغاء الموثق، ولا تعتمد على تعطيل المستخدم في المصدر وحده كدليل على انتهاء جلسة صادرة.

يُعد تقرير بيانات الاعتماد مفيداً لجرد كلمات مرور مستخدمي IAM ومفاتيح الوصول، لكنه لا يحل محل مراجعة تعيينات IAM Identity Center أو مراجعة سياسات ثقة الأدوار أو مراجعة سياسات حاويات S3. يمكن إنشاؤه وتنزيله عبر واجهات API للقراءة بعد التفويض؛ وقد يُعاد استخدام التقرير إذا أُنشئ حديثاً، لذا تحقق من طابعه الزمني قبل اعتباره دليلاً على تغيير قريب. خزّن التقرير فقط في موقع تدقيق معتمد لأنه يحتوي على معلومات حالة بيانات اعتماد الحساب، ولا تضع أي قيم سرية أو مفاتيح حية في درس أو بيانات محاكاة أو تذكرة.

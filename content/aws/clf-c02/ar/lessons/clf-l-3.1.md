---
id: clf-l-3.1
exam: clf-c02
exam_version: "exam guide revision 1.3 (2026-10-29), latest on the revisions page"
objective_ids: [clf-3.1]
lang: ar
title: "طرق النشر والتشغيل على AWS: وحدة التحكم وCLI وSDKs وCloudFormation والاتصال"
summary: "كيف يصل البشر والبرامج إلى AWS، ولماذا تتفوق البنية التحتية كرمز على النقرات اليدوية، ونماذج النشر السحابية والهجينة والمحلية، وخيارات ربط موقع بـ AWS."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/Welcome.html
    title: "What is CloudFormation? (AWS documentation)"
    checked: 2026-11-24
    expect: ["you create a template that describes all the aws resources that you want"]
  - url: https://docs.aws.amazon.com/cli/latest/userguide/cli-chap-welcome.html
    title: "What is the AWS CLI? (AWS documentation)"
    checked: 2026-11-24
    expect: ["command line"]
  - url: https://docs.aws.amazon.com/whitepapers/latest/aws-overview/types-of-cloud-computing.html
    title: "Types of cloud computing (Overview of Amazon Web Services whitepaper)"
    checked: 2026-11-24
    expect: ["hybrid deployment", "private cloud"]
  - url: https://docs.aws.amazon.com/directconnect/latest/UserGuide/Welcome.html
    title: "What is AWS Direct Connect? (AWS documentation)"
    checked: 2026-11-24
    expect: ["dedicated"]
  - url: https://docs.aws.amazon.com/vpn/latest/s2svpn/VPC_VPN.html
    title: "What is AWS Site-to-Site VPN? (AWS documentation)"
    checked: 2026-11-24
    expect: ["Site-to-Site VPN"]
  - url: https://docs.aws.amazon.com/AWSCloudFormation/latest/TemplateReference/aws-resource-ec2-subnet.html
    title: "AWS::EC2::Subnet resource reference and IPv4 subnet sample"
    checked: 2026-12-23
    expect: ["subnet with an ipv4 cidr", "vpcid", "availabilityzone"]
  - url: https://docs.aws.amazon.com/AWSCloudFormation/latest/TemplateReference/aws-resource-ec2-vpc.html
    title: "AWS::EC2::VPC resource reference"
    checked: 2026-12-23
    expect: ["aws::ec2::vpc", "cidrblock"]
  - url: https://docs.aws.amazon.com/cli/latest/reference/cloudformation/deploy.html
    title: "AWS CLI command reference: cloudformation deploy"
    checked: 2026-12-23
    expect: ["change set", "--no-execute-changeset"]
  - url: https://docs.aws.amazon.com/aws-certification/latest/cloud-practitioner-02/clf-02-revisions.html
    title: "CLF-C02 exam guide revisions (AWS certification documentation)"
    checked: 2026-12-24
    expect: ["1.3", "October 29, 2026"]
  - url: https://docs.aws.amazon.com/cloudshell/latest/userguide/working-with-aws-cloudshell.html
    title: "AWS CloudShell concepts (AWS documentation)"
    checked: 2026-12-24
    expect: ["Working in AWS Regions", "AWS_REGION", "persistent storage"]
  - url: https://docs.aws.amazon.com/cli/latest/reference/ec2/describe-instances.html
    title: "describe-instances (AWS CLI v2 command reference)"
    checked: 2026-12-24
    expect: ["--filters", "--query", "--region"]
  - url: https://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/cfn-lint.html
    title: "Validate templates with cfn-lint (AWS documentation)"
    checked: 2026-12-24
    expect: ["resource provider schemas", "before you send a template"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
:::brief أولويات السبرنت: بناء قابل للتكرار واتصال المستودعات
بنت شركة لوجستيات أول بيئة لها على AWS يدوياً عبر وحدة التحكم؛ وبعد ستة أشهر لم يعد أحد يعرف سبب وجود شبكة فرعية ثالثة، واستغرقت إعادة بناء بيئة الاختبار أسبوعين. وفي الوقت نفسه تحتاج المستودعات إلى رابط خاص مستقر للوصول إلى نظام المخزون لأن انقطاعات الإنترنت العام تعطل ساعات الذروة. يتطلب حل التذكرتين معاً اعتماد **البنية التحتية كرمز (AWS CloudFormation)** والاختيار الدقيق بين **AWS Site-to-Site VPN** و**AWS Direct Connect**.
:::

## طرق التفاعل مع واجهات AWS APIs

ترسل وحدة التحكم وCLI وSDKs طلبات مصادق عليها إلى واجهات AWS APIs، ويعتمد التفويض على الهوية النشطة وإجراء API.

| أداة الوصول | الواجهة | الاستخدام الأنسب |
|---|---|---|
| **AWS Management Console** | واجهة رسومية في المتصفح (مع **AWS Console Mobile App** لمهام المناوبة) | التعلم والاستكشاف ولوحات المراقبة والفحوصات البصرية لمرة واحدة |
| **AWS CLI** و**AWS CloudShell** | أداة سطر أوامر (`aws ...`)؛ يعمل **CloudShell** مصادقاً مسبقاً داخل المتصفح دون إعداد محلي | النصوص الإدارية القابلة للتكرار والمهام السريعة |
| **AWS SDKs** | مكتبات لغات برمجة (Python وJava وJS وGo و.NET) | استدعاء خدمات AWS مباشرة داخل شيفرة التطبيق |
| **AWS CloudFormation** و**AWS CDK** | **قوالب** YAML/JSON تصريحية تُنشر كـ **stacks** (مع **Change Sets** لمعاينة التحديثات)؛ و**CDK** يكتب القوالب بلغات برمجة مألوفة | **بنية تحتية كرمز (IaC)** قابلة للتكرار والتحكم بالإصدارات لبيئات الاختبار والإنتاج |

## قراءة الهوية وجرد محدود النطاق في AWS CloudShell

يوفر AWS CloudShell سطر أوامر مداراً في المتصفح يُطلق من وحدة تحكم AWS بعد تسجيل الدخول. يمرر CloudShell بيانات اعتماد جلسة وحدة التحكم إلى AWS CLI تلقائياً، فلا يحتاج المشغل إلى نسخ مفاتيح طويلة الأمد إلى الطرفية. كما أن بيئة CloudShell واعية بالمنطقة: اختيار Region يبدأ بيئة shell فيها ويضبط متغير البيئة `AWS_REGION` كقيمة افتراضية، ويمكن للخيار `--region` على مستوى الأمر تجاوز تلك القيمة لهذا الأمر فقط. غير أن محدد وحدة التحكم وتجاوز CLI أداتا سياق وليستا دليلاً على امتلاك الدور النشط صلاحية الوصول إلى الحساب المقصود.

طلب المشغل مخصص للقراءة فقط عمداً. استخدم أولاً STS لتحديد الحساب والهوية؛ والبيانات التجريبية المتوقعة هي الحساب `111122223333` والدور المنتحل `TrainingReadOnly`. إذا اختلف أي منهما، فتوقف فوراً ولا تجرب ملف تعريف أو منطقة أو دوراً آخر لفرض التطابق. بعد اجتياز الهوية فقط، استخدم أمر EC2 `describe-instances` مع تحديد صريح لمنطقة `eu-west-1` ووسم `Environment=training`. يضيّق استعلام JMESPath النتيجة إلى معرف المثيل والحالة ومنطقة Availability Zone. النتيجة الوحيدة في البيانات المحلية متوقفة في `eu-west-1a`. لا يعني التوقف أن المورد مجاني تماماً، إذ قد تستمر رسوم وحدات EBS المرفقة والموارد المحتفظ بها، بينما تتوقف رسوم حوسبة المثيل عادة.

الاختصار غير الآمن الشائع هو حذف عامل التصفية بعد استجابة فارغة. في البيانات التجريبية، يعيد تغيير الوسم إلى `production` القائمة `[]` عمداً؛ والصحيح هو الإبلاغ عن عدم وجود سجل تدريبي مطابق بدلاً من توسيع القراءة. وتعيد المنطقة الخاطئة أيضاً قائمة فارغة. توضح شارة البيئة أن هذه محاكاة محلية لا تنشئ اتصالاً بـ AWS ولا تثبت كفاية صلاحيات مستخدم حقيقي.

مساحة الدليل الرئيسي في CloudShell مخصصة لكل Region ومحدودة السعة، ولا ينتقل الدليل نفسه عند التبديل إلى منطقة أخرى، كما تُعاد تدوير المسارات المؤقتة عند انتهاء الجلسة. احتفظ بالملفات الدائمة في الدليل الرئيسي المدعوم ولا تحفظ بيانات اعتماد في مخرجات الدروس. وتذكّر أن توفر CloudShell لا يحل محل ضوابط الوصول في الحساب؛ فنجاح استدعاء الهوية لا يثبت تفويض إجراء EC2 اللاحق، وإذا رُفض استعلام الجرد فاحتفظ بالخطأ واطلب من مالك البيئة مراجعة الدور دون محاولة رفع الصلاحيات.

يعكس هذا التمرين هدف اختيار الواجهة في الامتحان: وحدة التحكم للاستكشاف البصري، وCloudShell لسطر الأوامر التفاعلي دون تثبيت محلي، وCLI المحلي للإدارة النصية، وSDKs لشيفرة التطبيق، وCloudFormation لإدارة الموارد التصريحية القابلة للتكرار.

```oca-lab
{
  "id": "clf-l-3-1-awscli-terminal",
  "type": "terminal",
  "title": "فحص حساب تدريب للقراءة فقط في AWS CloudShell",
  "prompt": "أكد أولاً حساب التدريب والدور. بعد ذلك فقط افحص المثيلات الموسومة بـ training في eu-west-1. توقف إذا كانت الهوية غير متوقعة.",
  "trademark": "Illustrative local AWS CLI fixture based on AWS documentation. Amazon Web Services and AWS are trademarks of Amazon.com, Inc. or its affiliates. OpenCert Academy is not affiliated with or endorsed by Amazon Web Services.",
  "promptText": "cloudshell$",
  "hostTitle": "فحص AWS CloudShell للقراءة فقط",
  "envBadge": "بيانات AWS CLI محلية",
  "welcome": "بيئة تدريب: الحساب المتوقع 111122223333 والدور TrainingReadOnly. تعمل المحاكاة محلياً ولا ترسل طلبات إلى AWS.",
  "helpText": "المهمة 1 هي الهوية. والمهمة 2 هي الجرد ولا تعيد المخرجات إلا بعد اجتياز الأمر الدقيق. أمر وسم production فحص سلبي اختياري.",
  "commands": {
    "aws ec2 describe-instances --region eu-west-1 --filters 'Name=tag:Environment,Values=production' --query 'Reservations[].Instances[].{InstanceId:InstanceId,State:State.Name,AZ:Placement.AvailabilityZone}' --output json": "[]",
    "aws ec2 describe-instances --region eu-west-2 --filters 'Name=tag:Environment,Values=training' --query 'Reservations[].Instances[].{InstanceId:InstanceId,State:State.Name,AZ:Placement.AvailabilityZone}' --output json": "[]"
  },
  "tasks": [
    {
      "id": "identity",
      "prompt": "المهمة 1: نفّذ استعلام الهوية الدقيق وتأكد من أن الحساب 111122223333 وأن ARN يحتوي على assumed-role/TrainingReadOnly/. توقف إذا فشل أي شرط.",
      "hint": "aws sts get-caller-identity --query '{Account:Account,Arn:Arn}' --output json",
      "accept": [
        "^aws sts get-caller-identity --query '\\{Account:Account,Arn:Arn\\}' --output json$"
      ],
      "output": "{\n  \"Account\": \"111122223333\",\n  \"Arn\": \"arn:aws:sts::111122223333:assumed-role/TrainingReadOnly/student\"\n}",
      "success": "تطابق الهوية حساب التدريب ودور القراءة فقط. مهمة الجرد متاحة الآن.",
      "diagnostics": [
        {
          "match": "^aws ec2 describe-instances",
          "why": "شغّل وتحقق من فحص هوية STS قبل طلب أي جرد EC2."
        },
        {
          "match": "^aws sts get-caller-identity",
          "why": "احتفظ باستعلام Account وArn الدقيق وبصيغة JSON."
        }
      ]
    },
    {
      "id": "inventory",
      "prompt": "المهمة 2: بعد تأكيد الهوية، اعرض فقط المثيلات الموسومة بـ training في eu-west-1 وأعد الحقول الثلاثة المطلوبة.",
      "hint": "aws ec2 describe-instances --region eu-west-1 --filters 'Name=tag:Environment,Values=training' --query 'Reservations[].Instances[].{InstanceId:InstanceId,State:State.Name,AZ:Placement.AvailabilityZone}' --output json",
      "accept": [
        "^aws ec2 describe-instances --region eu-west-1 --filters 'Name=tag:Environment,Values=training' --query 'Reservations\\[\\]\\.Instances\\[\\]\\.\\{InstanceId:InstanceId,State:State\\.Name,AZ:Placement\\.AvailabilityZone\\}' --output json$"
      ],
      "output": "[\n  {\n    \"InstanceId\": \"i-0123456789abcdef0\",\n    \"State\": \"stopped\",\n    \"AZ\": \"eu-west-1a\"\n  }\n]",
      "success": "أعادت القراءة المحدودة مثيل تدريب واحداً متوقفاً في eu-west-1a. عمليات Describe تقرأ الحالة فقط ولا تشغّل المثيل أو تعدله.",
      "diagnostics": [
        {
          "match": "^aws ec2 describe-instances --region eu-west-2",
          "why": "هذه التذكرة مقتصرة على eu-west-1. الاستجابة الفارغة في eu-west-2 فحص سلبي متعمد."
        },
        {
          "match": "^aws ec2 describe-instances --region eu-west-1 --filters 'Name=tag:Environment,Values=production'",
          "why": "هذا الفحص السلبي الاختياري يعيد قائمة فارغة وليس مطلوباً لإتمام المهمة."
        },
        {
          "match": "^aws ec2 describe-instances",
          "why": "احتفظ بالمنطقة الدقيقة ووسم Environment=training والاستعلام ثلاثي الحقول وصيغة JSON."
        }
      ]
    }
  ]
}
```

## مختبر تفاعلي: إكمال قالب CloudFormation YAML تصريحي

يقتبس هذا التمرين [مثال الشبكة الفرعية IPv4 الرسمي في CloudFormation](https://docs.aws.amazon.com/AWSCloudFormation/latest/TemplateReference/aws-resource-ec2-subnet.html#aws-resource-ec2-subnet--examples). أكمل `network.yaml` بربط `AppSubnetA` بالمعرف المنطقي `Vpc` واستخدام `10.20.1.0/24` ضمن نطاق `10.20.0.0/16` والمنطقة `eu-west-1a`.

```oca-lab
{
  "id": "clf-l-3-1-cfn-yaml",
  "type": "code",
  "lang": "yaml",
  "file": "network.yaml",
  "title": "إكمال والتحقق من VPC وشبكة فرعية في CloudFormation",
  "prompt": "أكمل network.yaml بحيث يضم Resources مورد Vpc ومورد AppSubnetA. يجب أن تستخدم الشبكة الفرعية Type AWS::EC2::Subnet وكتلة Properties وVpcId: !Ref Vpc وCidrBlock 10.20.1.0/24 وAvailabilityZone eu-west-1a. لا تستخدم التعليقات بديلاً عن خصائص YAML.",
  "trademark": "Simulated AWS CloudFormation Infrastructure-as-Code exercise. Amazon Web Services and AWS are trademarks of Amazon.com, Inc. or its affiliates. OpenCert Academy is not affiliated with or endorsed by Amazon Web Services.",
  "starter": "AWSTemplateFormatVersion: \"2010-09-09\"\nDescription: Repeatable inventory network\nResources:\n  Vpc:\n    Type: AWS::EC2::VPC\n    Properties:\n      CidrBlock: 10.20.0.0/16\n  AppSubnetA:\n    Type: AWS::EC2::Subnet\n    Properties:\n      VpcId: TODO\n      CidrBlock: TODO\n      AvailabilityZone: TODO\n",
  "hint": "داخل Resources > AppSubnetA استخدم Type: AWS::EC2::Subnet واضبط المسافات البادئة لـ Properties مع VpcId: !Ref Vpc وCidrBlock: 10.20.1.0/24 وAvailabilityZone: eu-west-1a.",
  "diagnostics": [
    {
      "match": "TODO",
      "why": "استبدل كل عنصر نائب في بنية YAML الفعلية."
    }
  ],
  "tests": [
    {
      "name": "يصرّح عن AppSubnetA كشبكة فرعية EC2 ضمن Resources",
      "mustMatch": "^Resources:[ \\t]*\\n(?:[ \\t]*(?:#[^\\n]*)?\\n)*  Vpc:[ \\t]*\\n(?:[ \\t]*(?:#[^\\n]*)?\\n)*    Type:[ \\t]*AWS::EC2::VPC[ \\t]*\\n(?:[ \\t]*(?:#[^\\n]*)?\\n)*    Properties:[ \\t]*\\n(?:[ \\t]*(?:#[^\\n]*)?\\n)*      CidrBlock:[ \\t]*10\\.20\\.0\\.0/16[ \\t]*\\n(?:[ \\t]*(?:#[^\\n]*)?\\n)*  AppSubnetA:[ \\t]*\\n(?:[ \\t]*(?:#[^\\n]*)?\\n)*    Type:[ \\t]*AWS::EC2::Subnet[ \\t]*$",
      "okMsg": "AppSubnetA مورد فعلي بالنوع المطلوب.",
      "failMsg": "ضع AppSubnetA تحت Resources واضبط Type على AWS::EC2::Subnet."
    },
    {
      "name": "يصرّح عن Vpc كـ EC2 VPC مع CIDR المطلوب",
      "mustMatch": "^Resources:[ \\t]*\\n(?:[ \\t]*(?:#[^\\n]*)?\\n)*  Vpc:[ \\t]*\\n(?:[ \\t]*(?:#[^\\n]*)?\\n)*    Type:[ \\t]*AWS::EC2::VPC[ \\t]*\\n(?:[ \\t]*(?:#[^\\n]*)?\\n)*    Properties:[ \\t]*\\n(?:[ \\t]*(?:#[^\\n]*)?\\n)*      CidrBlock:[ \\t]*10\\.20\\.0\\.0/16[ \\t]*$",
      "okMsg": "مورد Vpc يملك النوع والنطاق الأساسي المتوقعين.",
      "failMsg": "تحت Resources، صرّح عن Vpc بنوع AWS::EC2::VPC وCidrBlock بقيمة 10.20.0.0/16."
    },
    {
      "name": "يضع الخصائص المطلوبة داخل AppSubnetA Properties",
      "mustMatch": "^  AppSubnetA:[ \\t]*\\n(?:[ \\t]*(?:#[^\\n]*)?\\n)*    Type:[ \\t]*AWS::EC2::Subnet[ \\t]*\\n(?:[ \\t]*(?:#[^\\n]*)?\\n)*    Properties:[ \\t]*\\n(?:[ \\t]*(?:#[^\\n]*)?\\n)*      VpcId:[ \\t]*!Ref[ \\t]+Vpc[ \\t]*\\n(?:[ \\t]*(?:#[^\\n]*)?\\n)*      CidrBlock:[ \\t]*(?:10\\.20\\.1\\.0/24|\"10\\.20\\.1\\.0/24\"|'10\\.20\\.1\\.0/24')[ \\t]*\\n(?:[ \\t]*(?:#[^\\n]*)?\\n)*      AvailabilityZone:[ \\t]*(?:eu-west-1a|\"eu-west-1a\"|'eu-west-1a')[ \\t]*$",
      "okMsg": "القيم الثلاث متداخلة بشكل صحيح داخل Properties.",
      "failMsg": "حافظ على المسافات البادئة للقيم الثلاث تحت AppSubnetA > Properties."
    },
    {
      "name": "يشير إلى VPC المصرّح عنه بدلاً من نسخ معرف فعلي",
      "mustMatch": "^      VpcId:\\s*!Ref\\s+Vpc\\s*$",
      "okMsg": "يربط !Ref الشبكة الفرعية بالمعرف المنطقي للـ VPC ويعلن التبعية.",
      "failMsg": "استخدم VpcId: !Ref Vpc داخل Properties."
    },
    {
      "name": "يستخدم CIDR المطلوب ضمن نطاق VPC",
      "mustMatch": "^      CidrBlock:\\s*[\\\"\\']?10\\.20\\.1\\.0/24[\\\"\\']?\\s*$",
      "okMsg": "10.20.1.0/24 يقع ضمن نطاق 10.20.0.0/16.",
      "failMsg": "اضبط CidrBlock الفعلي على 10.20.1.0/24."
    },
    {
      "name": "يثبت شبكة المثال في eu-west-1a",
      "mustMatch": "^      AvailabilityZone:\\s*[\\\"\\']?eu-west-1a[\\\"\\']?\\s*$",
      "okMsg": "مثال التدريب موضوع صراحة في eu-west-1a.",
      "failMsg": "اضبط AvailabilityZone الفعلي على eu-west-1a."
    }
  ]
}
```

### التحقق المحلي والمرجع الصحيح المعروف

قبل رفع القالب، يستطيع مدقق محلي اكتشاف أخطاء المخطط التي قد لا يراها محرر النصوص. يشرح دليل `cfn-lint` الرسمي عمليات الفحص مقابل مخططات مزودي موارد CloudFormation والقواعد الإضافية، مع التأكيد على أن التحقق المحلي لا يعادل النشر الفعلي. في بيئة الاختبار المستخدمة للتحقق من هذا الدرس، يقبل `cfn-lint` 1.64.0 القالب المرجعي أدناه مع تنبيه W3010 واحد متوقع لأن المثال يسمّي `eu-west-1a` صراحة لتعليم خاصية AZ، بينما قد يفضّل قالب الإنتاج تصميماً مستقلاً عن المنطقة.

```yaml
AWSTemplateFormatVersion: "2010-09-09"
Description: Repeatable inventory network
Resources:
  Vpc:
    Type: AWS::EC2::VPC
    Properties:
      CidrBlock: 10.20.0.0/16
  AppSubnetA:
    Type: AWS::EC2::Subnet
    Properties:
      VpcId: !Ref Vpc
      CidrBlock: 10.20.1.0/24
      AvailabilityZone: eu-west-1a
```

قد يكون مستند YAML صحيحاً نحوياً ومع ذلك يظل قالب CloudFormation غير صالح. يجب أن يقع `VpcId` داخل `AppSubnetA.Properties`، ويجب أن يشير مرجع VPC إلى المعرف المنطقي بدقة، ويجب أن يناسب CIDR للشبكة الفرعية نطاق VPC دون تداخل مع شبكة فرعية أخرى. التعليق الذي يبدأ بـ `#` ليس خاصية، والسطر الذي يظهر صحيحاً لكنه بمسافة بادئة خاطئة لا ينتمي إلى مورد الشبكة الفرعية. يختبر هذا المختبر تلك العلاقات الهيكلية بدلاً من مجرد البحث عن الكلمات. لا يشمل المرجع جدول توجيه أو بوابة إنترنت أو مساراً عاماً، لذا فهو يصف تخصيص عناوين الشبكة الفرعية فقط لا إمكانية الوصول إلى الإنترنت.

بعد التحقق المحلي، استخدم مجموعة تغيير (change set) لفحص الأثر المقترح قبل التنفيذ. نجاح تشغيل `cfn-lint` لا يفحص صلاحيات الحساب أو الحصص أو توافر الخدمة الحي أو سلامة استبدال مورد قائم. راجع الحساب المستهدف وRegion واسم stack والإضافات والاستبدالات والحذوفات المقترحة. وإذا كان الاستبدال يؤثر على شبكة فرعية قيد الاستخدام، توقف وخطط للهجرة. وإذا فشل المورد أثناء النشر، اقرأ أحداث stack وأبقِ القالب هو المصدر الوحيد للحقيقة؛ إذ إن تعديل المورد يدوياً دون مواءمة IaC يجعل المراجعة اللاحقة والنشر المتكرر غير موثوقين.

## التحقق من القالب ثم مراجعة مجموعة التغيير قبل التطبيق

في حساب اختبار AWS معتمد، عدّل [مثال AWS CLI deploy](https://docs.aws.amazon.com/cli/latest/reference/cloudformation/deploy.html) لمعاينة stack المخزون. ينشئ الخيار `--no-execute-changeset` مجموعة التغيير ويتوقف قبل تطبيق الموارد، ويمكن فحص مجموعة التغيير المعلنة من علامة تبويب Change sets الخاصة بـ stack. تحقق من الحساب وRegion واسم stack أولاً، فقد تتضمن مجموعة التغيير على stack قائمة استبدالات أو حذوفات إضافة إلى الإضافات.

```bash
aws cloudformation deploy --template-file network.yaml \
  --stack-name inventory-test --region eu-west-1 --no-execute-changeset
```

يجمع stack الموارد المترابطة. المعرفان `Vpc` و`AppSubnetA` هما معرفان منطقيان داخل القالب، ويُترجم `!Ref Vpc` إلى معرف VPC الفعلي في الحساب المستهدف، مما يتيح لك إعادة استخدام القالب في حساب آخر دون نسخ معرف فعلي من النشر الأول. تستخدم CloudFormation هذا المرجع لتحديد وجوب إنشاء VPC قبل الشبكة الفرعية، ما يعفي المشغل من تنسيق ترتيب الإنشاء يدوياً.

تحقق من مجموعة التغيير للتأكد من مطابقة VPC والشبكة الفرعية لما تقصده. إذا أظهرت المعاينة استبدال شبكة فرعية قائمة، فافحص ما يستخدم تلك الشبكة وحدد نافذة هجرة قبل التطبيق. وحتى عندما تبدو مجموعة التغيير صحيحة، قد يفشل النشر بسبب الحصص أو الصلاحيات؛ لذا تابع أحداث stack لتحديد المورد الفاشل واستجابة الخدمة، ووثّق أي تغييرات طارئة يدوية ووائم القالب بعدها لكي يطابق النشر التالي الحالة المقصودة.

## نماذج النشر وخيارات الاتصال الهجين

افصل **نماذج النشر** (**Cloud** و**Hybrid** و**On-premises / Private Cloud**) عن **نماذج الخدمة** (IaaS وPaaS وSaaS):
- **Cloud**: تعمل جميع مكونات التطبيق بشكل أصيل داخل AWS.
- **Hybrid**: تربط الأنظمة المحلية القائمة (مثل المستودعات) مع أحمال عمل AWS.
- **On-premises (Private Cloud)**: موارد منشورة داخل مركز بياناتك الخاص باستخدام أدوات المحاكاة الافتراضية وإدارة الموارد.

| خيار الاتصال الهجين | المسار والتشفير | سرعة النشر | السيناريو الأنسب |
|---|---|---|---|
| **AWS Site-to-Site VPN** | نفق **IPsec** مشفّر عبر الإنترنت العام (الإعداد الشائع) | يعتمد على جاهزية بوابة العميل | ربط سريع ومنخفض التكلفة أو **مسار احتياطي** لـ Direct Connect |
| **AWS Direct Connect** | اتصال مخصص إلى موقع AWS Direct Connect مع خيارات تشفير منفصلة | يعتمد على توفير الدائرة المخصصة | عرض نطاق وزمن استجابة ثابتان لحركة المستودعات ومراكز البيانات الكثيفة |
| **AWS Client VPN** | VPN مُدار لأجهزة الحاسوب المحمولة الفردية | سريع | وصول الموظفين عن بُعد بأمان إلى موارد VPC الخاصة |

يستطيع فريق اللوجستيات اختبار **Site-to-Site VPN** أولاً إذا كانت بوابة المستودع الحالية تدعمه، غير أن VPN ما يزال يحتاج إلى مسار شبكة أساسي؛ فإذا انقطعت وصلة ISP الوحيدة للمستودع سيتعطل VPN المعتمد عليها أيضاً. ولتحسين المرونة يجب مراجعة الميل الأخير والمعدات إلى جانب طرف AWS. أما بالنسبة للموظفين الأفراد العاملين عن بُعد، فيختلف المتطلب ويمكن لـ **AWS Client VPN** ربط المستخدمين بدلاً من ربط شبكة مستودع كاملة.

قبل طلب **Direct Connect**، حدد موقع التسليم والدائرة المؤهلة والحساب والشبكات التي يجب أن تكون قابلة للوصول، وراجع VPN القائم كمسار احتياطي. وبمجرد تشغيل المسارين، اختبر تجاوز الفشل ضمن نافذة تغيير مجدولة وتأكد من أن عملاء المخزون ما زالوا يصلون إلى التطبيق، وتحقق من مسار العودة إلى جانب مسار الذهاب من المستودع؛ فقد ينجح اختبار الموجه بينما يبقى التطبيق غير قابل للاستخدام إذا سلكت حركة العودة مساراً مختلفاً أو حجب جدار حماية منفذ التطبيق.

:::predict توقع قبل التحقق: يحتاج مستودع إلى اتصال خاص بـ AWS **خلال 48 ساعة**، ويحتاج أيضاً إلى عرض نطاق مضمون خارج الإنترنت بعد ستة أشهر. أي مسار يُفعَّل هذا الأسبوع وأيهما يُطلب لما بعد ستة أشهر؟
انشر **AWS Site-to-Site VPN** هذا الأسبوع (سريع الإعداد عبر IPsec)، واطلب **AWS Direct Connect** لما بعد ستة أشهر (يتطلب دائرة مادية مخصصة) مع إبقاء VPN كمسار احتياطي.
:::

:::warning فخاخ شائعة في النشر والاتصال
- **الاعتقاد بأن AWS Direct Connect يشفّر البيانات افتراضياً**: إنه دائرة خاصة منفصلة عن الإنترنت العام وليست مشفّرة تلقائياً؛ أضف VPN أو MACsec عند الحاجة للتشفير.
- **الخلط بين نماذج النشر ونماذج الخدمة**: Cloud/Hybrid/On-premises نماذج نشر؛ وIaaS/PaaS/SaaS نماذج خدمة.
- **إغفال الاحتفاظ بالموارد عند حذف stack**: راجع أي `DeletionPolicy` وقيود الخدمة قبل التعامل مع الحذف كخطة تنظيف.
:::

:::exam-lens نقاط مراجعة CLF-C02 Domain 3 (clf-3.1)
- طابق طرق الوصول: **Console** (بصري لمرة واحدة)، و**CLI/CloudShell** (نصوص سطر الأوامر)، و**SDKs** (شيفرة التطبيق)، و**CloudFormation/CDK** (قوالب وstacks وchange sets قابلة للتكرار).
- افصل **نماذج النشر الثلاثة**: **Cloud** و**Hybrid** و**On-premises (Private Cloud)**.
- ميّز بين **AWS Site-to-Site VPN** و**AWS Direct Connect** و**AWS Client VPN**.
:::

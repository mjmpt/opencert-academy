---
id: clf-l-3.4
exam: clf-c02
exam_version: "exam guide revision 1.3 (2026-10-29), latest on the revisions page"
objective_ids: [clf-3.4]
lang: ar
title: "قواعد البيانات على AWS: RDS وAurora وDynamoDB والمحركات المخصصة"
summary: "المقارنة بين قواعد البيانات المُدارة ذاتياً والمُدارة من AWS، والعلائقية مقابل NoSQL، والمحركات المخصصة للتخزين المؤقت أو الرسوم البيانية أو المستندات، وكيف ينقل AWS DMS قاعدة بيانات بأقل توقف."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/AmazonRDS/latest/UserGuide/Welcome.html
    title: "What is Amazon RDS? (AWS documentation)"
    checked: 2026-11-24
    expect: ["relational database", "Db2"]
  - url: https://docs.aws.amazon.com/AmazonRDS/latest/AuroraUserGuide/CHAP_AuroraOverview.html
    title: "What is Amazon Aurora? (AWS documentation)"
    checked: 2026-11-24
    expect: ["MySQL", "PostgreSQL"]
  - url: https://docs.aws.amazon.com/amazondynamodb/latest/developerguide/Introduction.html
    title: "What is Amazon DynamoDB? (AWS documentation)"
    checked: 2026-11-24
    expect: ["serverless", "NoSQL"]
  - url: https://docs.aws.amazon.com/AmazonElastiCache/latest/dg/WhatIs.html
    title: "What is Amazon ElastiCache? (AWS documentation)"
    checked: 2026-11-24
    expect: ["cache", "Valkey"]
  - url: https://docs.aws.amazon.com/neptune/latest/userguide/intro.html
    title: "What Is Amazon Neptune? (AWS documentation)"
    checked: 2026-11-24
    expect: ["graph"]
  - url: https://docs.aws.amazon.com/documentdb/latest/developerguide/what-is.html
    title: "What is Amazon DocumentDB? (AWS documentation)"
    checked: 2026-11-24
    expect: ["MongoDB"]
  - url: https://docs.aws.amazon.com/dms/latest/userguide/Welcome.html
    title: "What is AWS Database Migration Service? (AWS documentation)"
    checked: 2026-11-24
    expect: ["migrate"]
  - url: https://docs.aws.amazon.com/AmazonRDS/latest/UserGuide/Concepts.MultiAZSingleStandby.html
    title: "Multi-AZ DB instance deployments for Amazon RDS (AWS documentation)"
    checked: 2026-12-24
    expect: ["standby DB instance", "can't use a standby replica to serve read traffic"]
  - url: https://docs.aws.amazon.com/cli/latest/reference/rds/describe-db-instances.html
    title: "describe-db-instances (AWS CLI Command Reference)"
    checked: 2026-12-24
    expect: ["Describes provisioned RDS instances", "DBInstanceIdentifier"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief تحديث قواعد بيانات منصة حجوزات سفر
تشغّل منصة حجوزات سفر Oracle على خادمين محليين حيث يمضي مديرو قواعد البيانات يومين كل ربع سنة في التحديث واختبار النسخ الاحتياطية، وقد تسبب تعطل قرص العام الماضي بانقطاع دام ست ساعات. وفي الوقت نفسه يحتاج فريق الهواتف إلى سلة تسوق لعروض البيع السريع تستجيب خلال أجزاء قليلة من الثانية بأي حجم، ويحتاج محللو الاحتيال إلى استعلامات تكشف شبكات البطاقات والأجهزة المشتركة. مطابقة كل نمط وصول مع **قواعد البيانات المُدارة المخصصة** في AWS و**AWS DMS** تزيل عطلات التحديث الفصلية وتخفض توقف التحويل لأقل من ساعة.
:::

## قواعد البيانات المُدارة ذاتياً على EC2 مقابل خدمات قواعد البيانات المُدارة في AWS

يكون تشغيل قاعدة بيانات مباشرة على **Amazon EC2** منطقياً فقط عند الحاجة إلى وصول لمستوى نظام التشغيل أو محرك قديم غير مدعوم، لأنك تبقى مسؤولاً عن تحديث نظام التشغيل والمحرك والنسخ الاحتياطي والنسخ المتماثل وتجاوز الفشل. الانتقال إلى **قاعدة بيانات مُدارة في AWS** ينقل التوفير والعتاد والتحديث والنسخ التلقائي وتجاوز فشل Multi-AZ إلى AWS بينما تركّز أنت على المخططات والاستعلامات والتشفير والأمان.

## مصفوفة قرار قواعد البيانات المخصصة في AWS

| حمل العمل / نمط الوصول | خدمة قاعدة بيانات AWS | حقائق الامتحان الأساسية |
|---|---|---|
| **SQL علائقي مُدار (6 محركات)** | **Amazon RDS** | يدعم **MySQL وPostgreSQL وMariaDB وOracle وMicrosoft SQL Server وIBM Db2**؛ **Multi-AZ** = توافر عالٍ وتجاوز فشل تلقائي؛ **Read Replicas** = توسيع القراءة |
| **MySQL / PostgreSQL سحابية أصلية واسعة النطاق** | **Amazon Aurora** | مبنية للسحابة ومتوافقة مع **MySQL** و**PostgreSQL** بتخزين موزع متعدد AZs يتوسع تلقائياً و**Aurora Serverless** |
| **مفتاح-قيمة / NoSQL serverless بأي حجم** | **Amazon DynamoDB** | **NoSQL serverless** بزمن استجابة في **آحاد المللي ثانية** وفوترة عند الطلب و**Global Tables** عبر المناطق |
| **تخزين مؤقت بالذاكرة بالميكروثانية** | **Amazon ElastiCache** | طبقة تخزين مؤقت مُدارة متوافقة مع **Valkey** وRedis OSS وMemcached (وليست مصدر السجل الأساسي) |
| **قاعدة بيانات ذاكرة دائمة Redis/Valkey** | **Amazon MemoryDB** | قاعدة بيانات بالذاكرة متوافقة مع Valkey/Redis OSS مع **متانة** كاملة متعددة AZs |
| **استعلامات الرسوم البيانية المترابطة** | **Amazon Neptune** | قاعدة بيانات **رسوم بيانية (graph)** مُدارة لكشف حلقات الاحتيال والشبكات الاجتماعية |
| **مستندات JSON متوافقة مع MongoDB** | **Amazon DocumentDB** | قاعدة بيانات مستندات JSON مُدارة تدعم برامج تشغيل **MongoDB** |
| **مستودع بيانات تحليلي بمقياس البيتابايت** | **Amazon Redshift** | مستودع بيانات عمودي OLAP لتقارير BI الثقيلة |

## تقليل التوقف مع AWS Database Migration Service (AWS DMS)

ينسخ **AWS DMS** البيانات من قاعدة محلية أو سحابية إلى AWS **بينما تبقى القاعدة المصدر متصلة وتقبل الحركة** (تحميل كامل مع التقاط التغييرات المستمر CDC). ويدعم الهجرات **المتجانسة** (Oracle -> RDS Oracle) و**غير المتجانسة** (Oracle -> Aurora PostgreSQL مقترناً بـ **AWS Schema Conversion Tool / DMS Schema Conversion**).

```bash
# قراءة التكوين المتحقق منه لمثيل قاعدة بيانات تدريبي واحد. هذا طلب للقراءة فقط.
aws rds describe-db-instances \
  --db-instance-identifier ledger-train \
  --query 'DBInstances[0].{Status:DBInstanceStatus,MultiAZ:MultiAZ,Endpoint:Endpoint.Address,Public:PubliclyAccessible}' \
  --region eu-west-1 \
  --output json
```

```json
{
  "Status": "available",
  "MultiAZ": true,
  "Endpoint": "ledger-train.abcexample.eu-west-1.rds.amazonaws.com",
  "Public": false
}
```

## فصل حماية تجاوز الفشل عن سعة القراءة

تحلّ ميزتا RDS الواردتان في التوقع مشكلتين مختلفتين تماماً. يحافظ نشر مثيل قاعدة بيانات Multi-AZ القياسي على نسخة احتياطية متزامنة في Availability Zone آخر لأغراض التوافر وتجاوز الفشل المُدار، لكن تلك النسخة الاحتياطية ليست نقطة نهاية لقراءة حركة التقارير. أما Read Replica فتستخدم نسخاً غير متزامن لخدمة استعلامات القراءة فقط المؤهلة، لذا قد تتأخر بياناتها قليلاً عن الكاتب. ويمثل RDS Multi-AZ DB cluster نوع نشر منفصلاً يضم كاتباً وقارئين اثنين يمكنهما خدمة القراءة والعمل كأهداف لتجاوز الفشل. تحقق دائماً من نوع النشر الفعلي بدلاً من افتراض أن كل تسمية تحتوي على Multi-AZ تملك سلوك القراءة نفسه.

بالنسبة لمنصة السفر، يحتاج كاتب الحجوزات إلى اتساق المعاملات وخطة استعادة، لذا يمكن لنشر Multi-AZ مدعوم معالجة عطل Availability Zone. أما سلة التسوق لعروض البيع السريع فلها نمط وصول قائم على المفتاح وطلب متغير بسرعة، وقد يناسبها DynamoDB أكثر من إجبارها على تصميم علائقي. وموجة تقارير المحللين المتزايدة خمس مرات سؤال مختلف: إذا كانت التقارير تتحمل تأخير النسخة وتستخدم القراءة فقط، تستطيع Read Replica تخفيف العبء عن الكاتب؛ أما إذا احتاجت أحدث القيم الملتزمة، فافحص أولاً خطط الاستعلام والفهارس وحدود الاتصال.

استخدم استجابة CLI للقراءة فقط أعلاه كدليل تكوين فقط. في هذه المحاكاة، يظهر `Status: available` و`MultiAZ: true` و`Public: false`، مما يوضح توافر المثيل وتفعيل Multi-AZ وعدم إتاحته للوصول العام، لكنها لا تثبت وقوع تجاوز فشل فعلي أو زمن استعادته أو قدرة العميل على الوصول إلى نقطة النهاية. القيمتان `ledger-train` و`abcexample` وهميتان للتدريب فقط.

ضع خطة قبول قابلة للقياس قبل اختيار الخدمة، مثل تحميل استعلام تقارير نموذجي بخمسة أضعاف التوازي المعتاد وتتبع زمن الاستجابة p95 وحمل معالج الكاتب قبل وبعد توجيه القراءة إلى النسخة المعتمدة، واختبار تجاوز الفشل في بيئة غير إنتاجية بشكل منفصل، مع الاحتفاظ بخطة تراجع تعيد نقطة نهاية الكاتب السابقة إذا تجاوز التأخير أو الأخطاء الحد المتفق عليه.

## تخطيط هجرة المحرك كعملية تغيير لا مجرد نسخ

يستطيع AWS DMS إجراء تحميل كامل والتقاط التغييرات المستمرة من المصدر، لكن مهمة النسخ العاملة وحدها لا تثبت جاهزية المخطط الهدف أو التطبيق. تحافظ الهجرة المتجانسة من Oracle إلى RDS Oracle على قدر أكبر من سلوك المحرك، بينما تتطلب الهجرة غير المتجانسة من Oracle إلى Aurora PostgreSQL تحويل المخطط واختبار التطبيق؛ إذ ينقل DMS البيانات بينما يساعد AWS Schema Conversion Tool أو DMS Schema Conversion في تحديد كائنات المخطط وتحويلها. وتستحق الإجراءات المخزنة وأنواع البيانات والتسلسلات ودوال SQL والصيغ الخاصة بالمورّد مراجعة صريحة.

لهجرة أولى منخفضة المخاطر، احصر الجداول وحجم البيانات التقريبي والتبعيات ومالك الاستعادة قبل البدء. أثناء التحميل الكامل تحقق من حالة المهمة وإحصاءات الجداول. وبعد لحاق CDC، قارن عدد الصفوف للجداول النموذجية وشغّل قراءات على مستوى التطبيق وتأكد من ظهور كتابات الاختبار في الهدف. اتفق مع مالك الخدمة على أقصى تأخير نسخ مقبول ونافذة تجميد كتابة نهائية قبل التحويل.

إذا فشل الهدف في القبول، أوقف التحويل وأبقِ الكاتب الأصلي هو المصدر المعتمد. لا توجّه بعض العملاء إلى الهدف بينما يواصل آخرون الكتابة على المصدر، لأن إعادة DNS بعد وصول كتابات إنتاجية إلى كلتا القاعدتين قد تفقد البيانات أو تفرقها. يجب أن تحدد خطة التغيير كيفية إيقاف الكتابة وحفظ السجلات وتحديد القاعدة المعتمدة ومواءمة أي تغييرات على الهدف فقط. يقلل AWS DMS زمن التوقف في الحالات المناسبة، لكنه لا يجعل التراجع آمناً تلقائياً.

```text
Travel booking database mapping:
- Core bookings (Oracle)   -> Amazon RDS for Oracle Multi-AZ (migrated live via AWS DMS)
- Flash-sale shopping cart -> Amazon DynamoDB (On-Demand serverless NoSQL)
- Hot session/search cache -> Amazon ElastiCache (Valkey)
- Fraud ring detection     -> Amazon Neptune (graph database)
```

:::predict توقع قبل التحقق: يحتاج تطبيق على **Amazon RDS** إلى (1) تجاوز فشل تلقائي عند تعطل Availability Zone، و(2) سعة إضافية لاستيعاب زيادة 5 أضعاف في تقارير القراءة فقط دون إرهاق القاعدة الأساسية. أي ميزتين تحلان المتطلبين؟
**1. RDS Multi-AZ** لتوفير نسخة احتياطية متزامنة للتوافر العالي وتجاوز الفشل التلقائي. **2. RDS Read Replicas** لتخفيف العبء وتوسيع حركة القراءة بشكل غير متزامن.
:::

:::warning فخاخ شائعة في امتحان قواعد البيانات
- **الخلط بين RDS Multi-AZ وRead Replicas**: Multi-AZ للتوافر وتجاوز الفشل؛ وRead Replicas لتوسيع القراءة.
- **اختيار DynamoDB لعمليات SQL JOIN المعقدة**: تنتمي تلك الاستعلامات إلى **RDS** أو **Aurora** العلائقيتين؛ بينما تتفوق **DynamoDB** في أنماط الوصول المعتمدة على المفاتيح.
- **اعتبار ElastiCache قاعدة بيانات دائمة أساسية**: ElastiCache ذاكرة مؤقتة متطايرة؛ اختر **MemoryDB** عند الحاجة إلى تخزين Valkey/Redis دائم.
:::

:::exam-lens نقاط مراجعة CLF-C02 Domain 3 (clf-3.4)
- طابق المحركات بسرعة: **RDS** (بما فيها **Db2**) و**Aurora** و**DynamoDB** و**ElastiCache** و**MemoryDB** و**Neptune** و**DocumentDB**.
- ميّز بين **Multi-AZ** (تجاوز فشل تلقائي) و**Read Replicas** (توسيع القراءة).
- اختر **AWS DMS** للهجرات المتجانسة أو غير المتجانسة بأقل توقف (مع **Schema Conversion Tool** عند تغيير المحرك).
:::

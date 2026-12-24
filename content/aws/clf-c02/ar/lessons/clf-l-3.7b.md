---
id: clf-l-3.7b
exam: clf-c02
exam_version: "exam guide revision 1.3 (2026-10-29), latest on the revisions page"
objective_ids: [clf-3.7]
lang: ar
title: "خدمات التحليلات على AWS: Kinesis وGlue وAthena وRedshift وEMR وAWS Quick"
summary: "سلسلة التحليلات من جمع البيانات المتدفقة إلى الفهرسة والاستعلام ومستودعات البيانات ولوحات المعلومات، وكيفية الاختيار بين Athena وRedshift وEMR وOpenSearch."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/aws-certification/latest/cloud-practitioner-02/cloud-practitioner-02-domain3.html
    title: "CLF-C02 exam guide, Domain 3: Cloud Technology and Services"
    checked: 2026-12-24
    expect: ["amazon athena, amazon kinesis, aws glue, amazon quick", "Amazon Quick"]
  - url: https://docs.aws.amazon.com/athena/latest/ug/what-is.html
    title: "What is Amazon Athena? (AWS documentation)"
    checked: 2026-12-24
    expect: ["SQL", "Amazon S3"]
  - url: https://docs.aws.amazon.com/glue/latest/dg/what-is-glue.html
    title: "What is AWS Glue? (AWS documentation)"
    checked: 2026-12-24
    expect: ["ETL"]
  - url: https://docs.aws.amazon.com/streams/latest/dev/introduction.html
    title: "What is Amazon Kinesis Data Streams? (AWS documentation)"
    checked: 2026-12-24
    expect: ["real time"]
  - url: https://docs.aws.amazon.com/quick/latest/userguide/what-is.html
    title: "What is AWS Quick? (AWS documentation)"
    checked: 2026-12-24
    expect: ["AWS Quick Sight", "business intelligence", "QuickSight APIs"]
  - url: https://docs.aws.amazon.com/cli/latest/reference/athena/get-query-execution.html
    title: "get-query-execution (AWS CLI Command Reference)"
    checked: 2026-12-24
    expect: ["query-execution-id"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief خط أنابيب بحيرة بيانات وقياس عن بعد لشركة تأمين
تحتفظ شركة التأمين بست سنوات من ملفات المطالبات بصيغة CSV وParquet في Amazon S3 لا يستطيع مديرو الأعمال الاستعلام عنها دون انتظار أسبوع من المطورين. وفي الوقت نفسه، ترسل 40,000 سيارة مؤمنة قياسات القيادة كل بضع ثوانٍ وتحتاج إلى تنبيهات سلامة خلال أقل من دقيقة، ويحتاج المكتب المالي إلى لوحة معلومات شهرية للتكاليف الإقليمية. ربط سلسلة التحليلات الخماسية في AWS يحل التدفق الفوري وتقارير SQL بدون خادم بوضوح.
:::

## كيف تتدفق سلسلة التحليلات في AWS من الأحداث الخام إلى لوحات المعلومات

```oca-walkthrough
{
  "id": "clf-l-3-7b-analytics-flow",
  "mode": "flow",
  "platform": "AWS Serverless Analytics & Streaming Pipeline",
  "title": "من قياس السيارات الفوري وبحيرات بيانات S3 إلى استعلامات SQL ولوحات AWS Quick Sight",
  "caption": "تستقبل Kinesis وData Firehose التدفقات الفورية إلى S3، وتزحف AWS Glue وتحول CSV إلى Parquet، وتشغل Amazon Athena استعلامات SQL بدون خادم على S3، وتعرض AWS Quick Sight لوحات معلومات تنفيذية.",
  "trademark": "مخطط معماري أصلي من OpenCert Academy مبني على وثائق AWS. Amazon Web Services وAWS علامتان تجاريتان لشركة Amazon.com, Inc. أو إحدى الشركات التابعة لها. OpenCert Academy غير تابعة لـ Amazon Web Services ولا معتمدة منها.",
  "nodes": [
    { "id": "kin", "role": "تدفق فوري", "label": "Kinesis وData Firehose" },
    { "id": "s3", "role": "بحيرة بيانات", "label": "Amazon S3" },
    { "id": "glue", "role": "فهرس وETL", "label": "AWS Glue" },
    { "id": "ath", "role": "SQL بدون خادم", "label": "Amazon Athena" },
    { "id": "qs", "role": "لوحات BI", "label": "AWS Quick Sight" }
  ],
  "edges": [
    { "from": "kin", "to": "s3", "label": "تسليم التدفق" },
    { "from": "s3", "to": "glue", "label": "زحف وتحويل إلى Parquet" },
    { "from": "glue", "to": "ath", "label": "جداول Data Catalog" },
    { "from": "ath", "to": "qs", "label": "تقارير مرئية" }
  ],
  "steps": [
    {
      "label": "1. جمع التدفقات الفورية والتفاعل معها (Kinesis + Data Firehose)",
      "note": "تستقبل Amazon Kinesis Data Streams القراءات الحية من 40,000 سيارة حتى تشير Lambda إلى الكبح العنيف خلال ثوانٍ، بينما تسلّم Amazon Data Firehose التدفقات الخام باستمرار إلى Amazon S3.",
      "activeNodes": ["kin", "s3"],
      "activeEdge": "kin->s3",
      "states": { "kin": "تنبيهات أقل من دقيقة", "s3": "بحيرة خام محفوظة" },
      "badge": "استخدم Kinesis عندما يجب معالجة البيانات في الوقت الفعلي فور وصولها"
    },
    {
      "label": "2. اكتشاف المخططات والتحويل إلى Parquet (AWS Glue)",
      "note": "تستنتج برامج زحف AWS Glue بدون خادم المخططات إلى Glue Data Catalog، وتحول مهام Glue ETL الليلية ملفات CSV الضخمة إلى ملفات Parquet مضغوطة ومقسمة.",
      "activeNodes": ["s3", "glue"],
      "activeEdge": "s3->glue",
      "states": { "glue": "CSV إلى Parquet مقسم" },
      "badge": "يخفض Parquet مع التقسيم تكلفة فحص SQL اللاحق بشكل كبير"
    },
    {
      "label": "3. تشغيل SQL مباشرة على S3 والدفع لكل استعلام (Amazon Athena)",
      "note": "تشغل Amazon Athena SQL القياسية مباشرة على S3 باستخدام Glue Data Catalog دون خوادم لإدارتها أو بيانات لتحميلها، وتحتسب الرسوم حسب كل TB يُفحص.",
      "activeNodes": ["glue", "ath"],
      "activeEdge": "glue->ath",
      "states": { "ath": "SQL بالدفع لكل استعلام" },
      "badge": "انتقل إلى Amazon Redshift عندما يبرر تخزين BI المتزامن الكثيف العناقيد"
    },
    {
      "label": "4. مشاركة لوحات BI في المتصفح (AWS Quick Sight)",
      "note": "يتصل AWS Quick Sight مباشرة بـ Athena أو Redshift أو S3 حتى يتصفح مديرو المالية خرائط التكاليف الإقليمية دون كتابة SQL أو الوصول إلى الحاويات الخام.",
      "activeNodes": ["ath", "qs"],
      "activeEdge": "ath->qs",
      "states": { "qs": "لوحة المالية مباشرة" },
      "badge": "اعرض الإجابات دون نقل البيانات الخام إلى جداول بيانات"
    }
  ]
}
```

## الاختيار بين خدمات التحليلات والاستعلام في AWS

| متطلب التحليلات | خدمة AWS | الفرق الأساسي في الامتحان |
|---|---|---|
| **استقبال ومعالجة تدفقات فورية** | **Amazon Kinesis Data Streams** / **Amazon Data Firehose** | تنبيهات تدفق بأجزاء من الثانية (Kinesis) وتسليم مُدار للتدفق إلى S3 أو Redshift أو OpenSearch (Firehose) |
| **ETL وفهرس بيانات وصفية بدون خادم** | **AWS Glue** | تستنتج برامج الزحف المخططات إلى **Data Catalog**؛ ويحول **ETL** بدون خادم CSV إلى Parquet |
| **SQL عشوائي بدون خادم مباشرة على S3** | **Amazon Athena** | بلا خوادم ولا تحميل بيانات؛ **الدفع لكل استعلام (البيانات المفحوصة)** |
| **مستودع بيانات عمودي بمقياس البيتابايت** | **Amazon Redshift** (وRedshift Serverless) | تقارير SQL تحليلية معقدة عالية التزامن عبر مجموعات بيانات مهيكلة كبيرة |
| **بيانات ضخمة Apache Spark / Hadoop مُدارة** | **Amazon EMR** | أطر معالجة البيانات الضخمة مفتوحة المصدر (Spark وHadoop وHive) |
| **بحث نصي كامل وتحليلات سجلات التطبيقات** | **Amazon OpenSearch Service** | محركات بحث ولوحات تحليلات سجلات تشغيلية تفاعلية |
| **لوحات ذكاء الأعمال (BI)** | **AWS Quick Sight** | لوحات متصفح بدون خادم وتحليل BI مدعوم بالذكاء الاصطناعي |

```sql
-- Serverless Amazon Athena query reading only the 2026 Parquet partition in S3
SELECT region, count(*) AS claims, sum(amount) AS total_cost
FROM claims
WHERE year = 2026
GROUP BY region
ORDER BY total_cost DESC;
```

:::predict توقّع قبل التحقق: يحتاج محلل إلى تشغيل عشرة استعلامات SQL عشوائية أسبوعياً على ملفات Parquet موجودة بالفعل في Amazon S3 دون أي خوادم لإدارتها، بينما يشغل فريق آخر تقارير BI يومية كثيفة ومتزامنة عبر 50 TB من جداول مستودع مهيكلة. طابق كل فريق مع خدمة AWS المناسبة.
**1. Amazon Athena** لاستعلامات SQL العشوائية بدون خادم والدفع لكل استعلام مباشرة على S3. **2. Amazon Redshift** لتخزين البيانات المهيكلة الكثيف عالي التزامن.
:::

:::warning فخاخ شائعة في امتحان التحليلات
- **استخدام Amazon Athena لتنبيهات قياس عن بعد فورية بأجزاء من الثانية**: تستعلم Athena كائنات S3 المخزنة؛ واستخدم **Amazon Kinesis Data Streams** لأحداث التدفق الفوري.
- **الخلط بين Amazon Quick وقاعدة بيانات**: **AWS Quick Sight** خدمة **تصور ولوحات BI** تعمل فوق Athena أو Redshift أو S3.
- **تخطي Glue ETL وتحويل Parquet**: فحص ملفات CSV الخام غير المضغوطة في Athena يرفع زمن الاستجابة ورسوم الاستعلام لكل TB.
:::

:::exam-lens نقاط مراجعة CLF-C02 Domain 3 (clf-3.7 التحليلات)
- طابق الخدمات السبع بوضوح: **Kinesis / Firehose** (تدفق فوري)، و**AWS Glue** (ETL بدون خادم وData Catalog)، و**Athena** (SQL بدون خادم على S3 بالدفع لكل فحص)، و**Redshift** (مستودع بيانات عمودي بمقياس البيتابايت)، و**EMR** (Spark/Hadoop مُدار)، و**OpenSearch Service** (بحث وتحليلات سجلات)، و**AWS Quick Sight** (لوحات BI داخل AWS Quick).
:::

## فحص تنفيذ Athena دون تشغيل استعلام

يبلغ محلل مالي أن تقرير Athena الشهري فحص 18 GiB بدلاً من 2 GiB المتوقعة. يجب على المشغل فحص بيانات وصفية لتنفيذ الاستعلام المكتمل قبل تغيير جدول أو إعادة تشغيل SQL. معرف تنفيذ الاستعلام مثال خيالي من سجل تدريبي. تقرأ `get-query-execution` ذلك التنفيذ المحفوظ؛ ولا ترسل أو تنفذ استعلاماً آخر ولا تقرأ صفوف نتيجة الاستعلام ولا تغير الجدول. ومع ذلك تبقى الحساب وRegion وأذونات مجموعة العمل ومعرف الاستعلام مهمة لأن الواجهة لا تعيد إلا تنفيذاً ظاهراً للمتصل.

```bash
# Read metadata for an existing, completed training query. This does not execute SQL.
aws athena get-query-execution \
  --region us-east-1 \
  --query-execution-id 11111111-2222-3333-4444-555555555555 \
  --query 'QueryExecution.{State:Status.State,ScannedBytes:Statistics.DataScannedInBytes,OutputLocation:ResultConfiguration.OutputLocation,WorkGroup:WorkGroup}' \
  --output json
```

قد تعيد بيانات تدريبية `SUCCEEDED` و`19327352832` بايت مفحوص (18 GiB) ومسار مخرجات تحت بادئة خيالية `s3://training-results/`. يقارن المشغل البايتات المفحوصة، لا الزمن المنقضي فقط، مع القسم ونطاق التاريخ المتوقعين في التذكرة. إذا كانت النتيجة 2 GiB واكتمل الاستعلام بنجاح، فسجل نتيجة الفحص وافحص ما إذا كانت الفاتورة غير المتوقعة استخدمت استعلاماً أو مجموعة عمل أخرى. وإذا أظهر الاستعلام المحفوظ 18 GiB، فافحص أقسام الجدول وعوامل التصفية وتنسيقات الملفات قبل الموافقة على تشغيل آخر. هذا الأمر قراءة لبيانات وصفية للتنفيذ. لا يفرض رسوم Athena لفحص الجدول مرة أخرى ولا يثبت أن الاستعلام الأصلي كان رخيصاً عند تشغيله. تحتسب Athena رسوم الاستعلامات المنفذة وفق التسعير وتهيئة مجموعة العمل المنطبقة؛ ولا يشغل هذا الدرس أياً منها.

## إبقاء مسؤوليات سلسلة التحليلات متمايزة

تقبل Kinesis Data Streams سجلات تدفق يمكن للتطبيق معالجتها عند وصولها. وAmazon Data Firehose مسار تسليم مُدار يمكنه تخزين البيانات المتدفقة مؤقتاً وتسليمها إلى وجهات مدعومة. وهما خياران متكاملان وليسا اسمين متبادلين لعملية واحدة. في حالة قياس السيارات، استخدم مسار معالجة التدفق عندما يكون المتطلب تفاعلاً سريعاً للتطبيق، وخدمة تسليم عندما يكون المتطلب الأساسي توصيلاً مُداراً إلى وجهة مثل بحيرة بيانات S3. استعلام Athena الليلي على الكائنات الواصلة ليس استجابة أحداث بأجزاء من الثانية.

يوفر AWS Glue قدرات تكامل البيانات والفهرسة. يمكن لبرنامج زحف أن يستنتج مخططاً ويحدث بيانات الفهرس الوصفية، بينما يمكن لمهمة ETL تحويل البيانات. ولا يصلح برنامج الزحف تلقائياً سجلات المصدر التالفة ولا يضمن أن تخطيط الأقسام فعال. تشغل Athena SQL على مصادر بيانات مدعومة، وغالباً البيانات في S3، وتحتسب رسوم تنفيذ الاستعلام وفق البيانات المفحوصة وقواعد التسعير. وRedshift مستودع بيانات لأحمال التحليلات المتكررة واحتياجات التزامن. ويشغل EMR أطر البيانات الضخمة المُدارة مثل Spark. ويدعم OpenSearch Service أنماط البحث والتحليلات التشغيلية. ويجب على مالك البيانات تسجيل النظام الذي يعد مصدر الحقيقة، ومكان كتابة نتائج الاستعلامات، ومن يستطيع قراءتها.

خدمة ذكاء الأعمال هي **AWS Quick Sight**، وهي ميزة داخل منصة **AWS Quick** الأوسع. AWS Quick هو المنتج الجامع لقدرات تمتد الآن إلى ما بعد لوحات المعلومات. وتبقى Quick Sight ميزة التحليلات والتصور: تتصل بالبيانات وتدعم التحليلات ولوحات المعلومات وتحتفظ بمساحة الأسماء المعروفة `quicksight` في واجهات API والتكاملات الحالية. التذكرة التي تطلب لوحة مالية إقليمية تُطابق AWS Quick Sight. ولا ينبغي الرد على تذكرة تطلب منصة AWS Quick الأوسع بأنها "مجرد خدمة لوحات معلومات".

فحص قبول آمن لتجربة لوحة المعلومات هو التحقق من أن التقرير يعرض الحساب والشهر والعملة وبُعد التكلفة المتفق عليها، وأن تحديثه أو مصدر بياناته يطابق بيانات Athena أو المستودع المقصودة. والفحص الفاشل هو لوحة تُحمَّل بنجاح لكنها تجمع كل المناطق معاً أو تستخدم نطاق تاريخ قديماً. قد يكون العرض صحيحاً بينما بياناته الواردة خاطئة. احتفظ باسم التقرير وإعدادات عوامل التصفية والمصدر وطابع وقت التحديث حتى يتمكن المكتب المالي من إعادة إنتاج النتيجة.

:::predict لوحة المعلومات الشهرية بطيئة، ويُطلب من المهندس إثبات ما إذا كان استعلام Athena سابق قد اكتمل وكم من بيانات المصدر فحص. أي أمر فحص للقراءة فقط، وما الذي قد يحمل رسوم فحص الاستعلام؟
استخدم `aws athena get-query-execution` مع معرف التنفيذ المعروف لفحص الحالة المحفوظة وإحصاءات الفحص. لا ينفذ SQL. إرسال استعلام أو إعادة تشغيله هو العملية التي تعالج البيانات وقد تحمل رسوم استعلام Athena. وإذا أظهرت البيانات الوصفية فحصاً كبيراً، فافحص الأقسام وعوامل التصفية قبل إعادة التشغيل.
:::

:::warning لا تخلط فحص البيانات الوصفية باختبار استعلام
نداء `get-query-execution` الناجح يثبت أن المتصل يستطيع فحص سجل التنفيذ ذلك. لا يعيد تشغيل SQL ولا يتحقق من المحتوى الحالي للجدول ولا يثبت أن تقريراً جديداً سيفحص عدد البايتات نفسه. سجّل مجموعة العمل ومعرف التنفيذ وافحص الحالة المحفوظة قبل اختيار استعلام اختبار منفصل.
:::

:::exam-lens التعرف على التحليلات للهدف clf-3.7
تدعم Kinesis Data Streams استقبال ومعالجة التدفق الفوري. وتسلم Data Firehose سجلات التدفق إلى وجهات مدعومة. ويفهرس Glue ويحول. وAthena هي SQL بدون خادم تُستخدم عادة على بيانات S3. وRedshift مستودع بيانات، ويشغل EMR أطر البيانات الضخمة، ويدعم OpenSearch البحث والتحليلات التشغيلية. AWS Quick هي المنصة الأوسع، بينما AWS Quick Sight ميزة BI ولوحات المعلومات فيها. قراءة البيانات الوصفية بـ `GetQueryExecution` من Athena تفحص تنفيذاً موجوداً ولا تشغل SQL.
:::

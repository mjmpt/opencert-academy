---
id: clf-l-4.3
exam: clf-c02
exam_version: "exam guide revision 1.3 (2026-10-29), latest on the revisions page"
objective_ids: [clf-4.3]
lang: ar
title: "دعم AWS والموارد التقنية: اختر مسار التصعيد الصحيح"
summary: "طابق مستويات AWS Support الحالية مع احتياجات التصعيد التقني، وميّز Trusted Advisor من AWS Health، واعثر على الوثائق أو الشريك أو Marketplace أو قناة الإبلاغ عن إساءة الاستخدام المناسبة."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/awssupport/latest/user/aws-support-plans.html
    title: "AWS Support plans (AWS Support User Guide)"
    checked: 2026-12-24
    expect: ["AWS Business Support+", "AWS Enterprise Support", "AWS Unified Operations", "24x7 phone, web, and chat"]
  - url: https://docs.aws.amazon.com/awssupport/latest/user/support-plans-eos.html
    title: "Developer, Business, and Enterprise On-Ramp end of support (AWS Support User Guide)"
    checked: 2026-12-24
    expect: ["January 1, 2027", "throughout 2026", "AWS GovCloud (US) Region"]
  - url: https://docs.aws.amazon.com/awssupport/latest/user/trusted-advisor.html
    title: "AWS Trusted Advisor (AWS Support User Guide)"
    checked: 2026-12-24
    expect: ["save money", "Service Limits category", "all Trusted Advisor checks"]
  - url: https://docs.aws.amazon.com/health/latest/ug/what-is-aws-health.html
    title: "What is AWS Health? (AWS documentation)"
    checked: 2026-12-24
    expect: ["AWS Health Dashboard", "Amazon EventBridge", "AWS Health API"]
  - url: https://docs.aws.amazon.com/health/latest/ug/cloud-watch-events-integration.html
    title: "Configuring Amazon EventBridge for AWS Health (AWS documentation)"
    checked: 2026-12-24
    expect: ["specific AWS Health events", "when events change"]
  - url: https://docs.aws.amazon.com/marketplace/latest/buyerguide/what-is-marketplace.html
    title: "What is AWS Marketplace? (AWS documentation)"
    checked: 2026-12-24
    expect: ["third-party software"]
  - url: https://docs.aws.amazon.com/aws-certification/latest/cloud-practitioner-02/cloud-practitioner-02-domain4.html
    title: "CLF-C02 exam guide, Domain 4: Billing, Pricing, and Support"
    checked: 2026-12-24
    expect: ["AWS Support plans", "AWS knowledge center", "AWS Trust and Safety team"]
  - url: https://docs.aws.amazon.com/cli/latest/reference/support/describe-services.html
    title: "AWS CLI reference: describe-services"
    checked: 2026-12-24
    expect: ["--service-code-list", "SubscriptionRequiredException"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief انقطاع الدفع في الساعة 03:00
تتعطل واجهة برمجة تطبيقات الدفع لدى سلسلة متاجر تجزئة إقليمية أثناء بيع العطلات. يحتاج المهندس المناوب إلى مساعدة تقنية، وإشعار صيانة من AWS يخص الحساب، ودليل حول خطر تهيئة محتمل. كما يسأل مدير العمليات هل تستطيع خطة الدعم الخاصة بالشركة توفير جهة اتصال حساب مسماة لمراجعة البنية. يجب أن يوجه الفريق كل طلب إلى الخدمة والمستوى الصحيحين بدلاً من فتح تذكرة غامضة واحدة لكل شأن.
:::

## اختيار خطة دعم من المتطلب

| الخطة الحالية | استخدمها عندما تتطلب التذكرة | حد الخدمة الذي يجب تذكره |
|---|---|---|
| **Basic Support** | مساعدة الحساب أو الفوترة، وزيادات حصة الخدمة (service quota increases)، والوثائق، والمنتديات، ورؤية أساسية لحالة الخدمة. | لا توفر حالات دعم تقنية مع مهندسي Cloud Support. وتتضمن Basic مجموعة مختارة من فحوصات Trusted Advisor. |
| **AWS Business Support+** | وصول على مدار 24x7 إلى مهندسي Cloud Support عبر الهاتف والويب والدردشة، مع أكثر من 500 فحص لـ Trusted Advisor وواجهة AWS Support API. | تذكر إرشادات AWS الحالية أقل من 30 دقيقة للتفاعل البشري في الحالات الحرجة لتعطل النظام. تحقق من صفحة الخطة الحالية للأهلية وفئة الحالة الدقيقة. |
| **AWS Enterprise Support** | مدير حساب تقني معين (Technical Account Manager، TAM)، ومراجعات استراتيجية، واستجابة تصل إلى 15 دقيقة للحالات الحرجة للإنتاج. | التميز في قدرات التصعيد هو TAM المسمى والمشاركة الاستباقية الأعمق. |
| **AWS Unified Operations** | شراكة تشغيلية أعمق لأحمال العمل الحرجة، مع TAM معين ومهندس متخصص بالمجال (Domain Specialist Engineer)، وإرشاد معماري، وإدارة أحداث، وأدلة تشغيل (runbooks). | إنه أعلى مستوى مشاركة، وليس مجرد اسم آخر لحالة دعم قياسية. |

تغيرت استحقاقات الدعم وأسماء الخطط. واعتباراً من **24 ديسمبر 2026**، تدرج AWS Basic وAWS Business Support+ وAWS Enterprise Support وAWS Unified Operations كتشكيلة الخطط الحالية. ويستطيع العملاء الحاليون على Developer Support وBusiness Support الكلاسيكية متابعة خططهم أو اختيار الترقية قبل 1 يناير 2027. ويجري نقل عملاء Enterprise On-Ramp إلى Enterprise Support عند تجديد العقد أو في دفعات دورية خلال عام 2026 مع إشعار بريدي مسبق. وتذكر AWS استثناءً في GovCloud (US) تبقى فيه الخطط القديمة Developer وBusiness وEnterprise On-Ramp متاحة. لا تعرض اسماً قديماً كخطة قابلة للاختيار حديثاً في Region تجارية عادية.

تصف صفحات الخطط المنشورة أهداف الاستجابة حسب خطورة الحالة والخطة. وهي أهداف لأول تفاعل بشري وليست وعداً بحل الحادثة بالكامل في ذلك الوقت. يجب على المدير الذي يحتاج إلى TAM معين اختيار Enterprise Support أو أعلى؛ فالانتقال من Basic إلى Business Support+ يوفر حالات تقنية لكنه لا يعين TAM بحد ذاته. لانتقال ترحيل مباشر أو إطلاق كبير، أكد أي متطلب لتخطيط الأحداث بصورة منفصلة. خطة الدعم لا تجعل التغيير آمناً تلقائياً ولا تستبدل خطة تراجع مختبرة.

## توجيه الحادثة إلى مصدر دقيق للأدلة

أثناء انقطاع الدفع، ميّز أولاً أعراض التطبيق من أحداث جانب AWS. يستطيع المهندس فحص AWS Health Dashboard للتغييرات المجدولة الخاصة بالحساب والموارد المتأثرة. ويمكن أيضاً توجيه أحداث AWS Health باستخدام Amazon EventBridge، بما يتيح لفريق العمليات تنبيه قناة الحوادث عند وصول أحداث مطابقة. لوحة المعلومات وتسليم أحداث EventBridge متاحان لجميع عملاء AWS. أما الوصول إلى AWS Health API فيعتمد على الخطة والتوفر الإقليمي الحالي للخطة. وحدث صحة خدمة عام ليس دليلاً على تأثر موارد المتجر نفسها؛ تحقق من نطاق الحدث والموارد المتأثرة قبل تغيير حركة المرور.

يجيب AWS Trusted Advisor على سؤال مختلف: "هل في تهيئة AWS لدينا مشكلة أو فرصة تحسين؟" يمكن أن تشمل توصياته تحسين التكلفة والأداء والأمان والتسامح مع الأعطال وحدود الخدمة والتميز التشغيلي. تملك Basic Support جميع فحوصات حدود الخدمة ومجموعة مختارة من فحوصات الأمان والتسامح مع الأعطال، مع متطلبات تحديث يدوي لبعض الفحوصات. وتوفر Business Support+ وEnterprise Support وUnified Operations جميع فحوصات Trusted Advisor والوصول إلى API. Trusted Advisor خدمة توصيات؛ فلا تنفذ كل معالجة تلقائياً وليست تغذية أحداث لانقطاع AWS.

يستطيع فريق الحادثة استخدام تسلسل أدلة بسيط. سجّل الحساب المتأثر وRegion ومعرفات الموارد ووقت الملاحظة الأولى ورسالة الخطأ ونافذة التغيير الأخيرة. افحص AWS Health بحثاً عن أحداث مطابقة تخص الحساب. وافحص لوحات حالة الخدمات بحثاً عن أحداث عامة مستقلة. ثم راجع القياس التشغيلي الموثوق ونتيجة Trusted Advisor إذا كان السبب محتملاً في التهيئة. وإذا سمى إشعار AWS Health إجراء صيانة على مورد، فسجّل التاريخ الموصى به والمالك. وإذا أوصت نتيجة Trusted Advisor بتغيير شبكة أو أمان، فتحقق من التوصية في الخدمة وعملية التغيير المعنية قبل تطبيقها. لا تعامل أي نتيجة كتعليمات لإجراء تغيير إنتاجي غير مراجع.

## العثور على المساعدة المناسبة للعمل

يوفر AWS Prescriptive Guidance أنماط الترحيل والتحديث والعمليات. ويحتوي AWS Knowledge Center على إجابات للأخطاء الشائعة وأسئلة الخدمات. وAWS re:Post هو موقع الأسئلة والأجوبة المجتمعي من AWS حيث يمكن لموظفي AWS وأعضاء المجتمع المساهمة. والوثائق وأوراق أفضل الممارسات متاحة حتى عندما لا يملك الفريق خطة دعم تقني مدفوعة. الترتيب عملي: ابحث في وثائق الخدمة المحددة ونص الخطأ؛ راجع مقالاً ذا صلة في Knowledge Center؛ استشر Prescriptive Guidance عندما يكون الاحتياج نمطاً أوسع؛ ثم استخدم re:Post للنقاش المجتمعي. أما مشكلة الإنتاج التي تحتاج إلى مهندس AWS فتتطلب خطة تسمح بحالات الدعم التقني.

للمساعدة الخارجية، تضم AWS Partner Network شركاء استشاريين أو شركاء خدمات مُدارة وبائعي برمجيات. يستطيع Systems Integrator المساعدة في الاستكشاف أو الترحيل أو العمليات المُدارة؛ ويزود Independent Software Vendor بمنتج قد يعمل على AWS أو يتكامل معها. وAWS Marketplace كتالوج يستطيع العملاء فيه اكتشاف برامج وبيانات وخدمات طرف ثالث وشراءها ونشرها. قد يظهر منتج Marketplace على فاتورة AWS، لكن شروط دعم البائع نفسه قد تظل سارية. وAWS Professional Services التزامات استشارية متخصصة من AWS نفسها وليست إدراجاً في Marketplace طرف ثالث.

أبلغ عن إساءة الاستخدام المشتبه بها الصادرة من موارد AWS إلى فريق AWS Trust and Safety عبر قناة الإبلاغ عن الإساءة. تتضمن الأمثلة البريد غير المرغوب فيه وفحص المنافذ والمحتوى الضار أو نشاط حجب الخدمة. سؤال الفوترة أو انقطاع خدمة عادي ينتمي إلى قناة مختلفة. احفظ عنوان المصدر الملاحظ والنطاق الزمني والوجهة والسجلات ذات الصلة عند الإبلاغ عن إساءة، وتجنب التفاعل مع الفاعل المشتبه به. لا ينبغي استخدام حالة دعم عادية بديلاً عن تقرير Trust and Safety.

لعملية تصعيد قائمة على CLI، استرجع أكواد الخدمة والفئات الحالية أولاً. يتطلب الاستدعاء التالي للقراءة استحقاق Support API. تحقق من الخدمة المتأثرة واختر أكواد الفئة والخطورة المنطبقة قبل فتح حالة.

```bash
aws support describe-services \
  --region us-east-1 \
  --query 'services[].{Name:name,Code:code,Categories:categories[].code}' \
  --output json
```

## تطبيق مسار التصعيد على حالة الدفع

لنفترض أن المتجر يؤكد أن نقطة نهاية RDS الخاصة به غير قابلة للوصول بينما تفشل فحوصات سلامة مهام التطبيق. يسجل المهندس المناوب معرف قاعدة البيانات وRegion ووقت البدء وخطأ التطبيق وآخر طلب ناجح معروف والنشر الأخير. وإذا عرض AWS Health Dashboard مورد RDS متأثراً أو تغييراً مجدولاً، يربط المهندس ذلك الحدث بسجل الحادثة. وإذا لم يظهر حدث مطابق، فغيابه لا يثبت أن تهيئة التطبيق صحيحة؛ تابع فحوصات السلامة والشبكة العادية. ويستطيع الفريق فتح حالة تقنية فقط عندما تتضمن الخطة المشترك فيها حالات تقنية. يجب أن يذكر ملخص الحالة أثر العمل والأدلة الملاحظة لا مجرد "قاعدة البيانات متعطلة".

إذا طلب الفريق وصولاً هندسياً على مدار 24x7، فإن Business Support+ هي قدرة الخطة الحالية ذات الصلة. وإذا تضمن المتطلب جهة اتصال حساب تقنية معينة لمراجعات البنية السنوية، فإن Enterprise Support هي المستوى الأدنى الذي يطابق الحاجة المذكورة بوضوح. ويمكن النظر في Unified Operations عندما يحتاج عبء عمل حرج إلى علاقة تشغيلية مستمرة أعمق ومهندسين متخصصين وإدارة أحداث وأدلة تشغيل جاهزة. وعلى المشتري مقارنة التكلفة والنطاق المنشورين مع المشاركة المطلوبة بدلاً من اختيار مستوى من اسمه فقط. ولا تلغي أي خطة دعم الحاجة إلى الاحتفاظ بملكية الحادثة واختبار الاستعادة واتباع ضوابط التغيير في المؤسسة.

:::predict يطلب مدير ضابطين: تنبيهاً عندما تجدول AWS تغييراً يؤثر في مورد RDS، وفحصاً دورياً للتخزين غير المشفر أو توصيات تهيئة أخرى. أي الخدمتين تناسبان ذلك، وأي حقيقة عن الخطة تهم إذا أراد الفريق فتح حالة تقنية؟
استخدم AWS Health، مع تكامل اختياري مع Amazon EventBridge، لأحداث جانب AWS التي تؤثر في الحساب أو الموارد. واستخدم AWS Trusted Advisor لتوصيات التهيئة. لا توفر Basic Support حالات تقنية مع مهندسي Cloud Support؛ أما خطة الدعم التقني المدفوعة الحالية مثل AWS Business Support+ فتوفرها. وTAM المسمى قدرة تخص Enterprise Support.
:::

:::warning لا تخلط بين حدث ونتيجة واستجابة مهندس
يبلغ AWS Health عن أحداث AWS ومعلومات الموارد المتأثرة. ويحلل Trusted Advisor التهيئة مقابل الفحوصات والتوصيات. وتمنح حالة الدعم العميل المسموح له قناة إلى موظفي AWS التقنيين. هذه الأدوار مختلفة. تأكد من أن الحدث يسمي الحساب أو المورد فعلاً، وتحقق من النتيجة بأدلة التهيئة الحالية، وحدد خطورة الحالة من الأثر الموثق بدلاً من اختيار تسمية "عاجل" لتجاوز العملية.
:::

:::exam-lens هدف CLF-C02 clf-4.3: تحديد الموارد التقنية وخيارات الدعم
تتعامل Basic مع مساعدة الحساب والفوترة وزيادات الحصص. وتقدم Business Support+ حالات تقنية على مدار 24x7 وجميع فحوصات Trusted Advisor. وتضيف Enterprise Support TAM معيناً واستجابة أسرع للحالات الحرجة للإنتاج. وتضيف Unified Operations إرشاداً تشغيلياً أعمق. يراجع Trusted Advisor التهيئة، بينما يبلغ AWS Health عن أحداث الخدمة والحساب. ويخدم AWS Prescriptive Guidance وKnowledge Center وre:Post أغراض المساعدة الذاتية المختلفة. وAWS Marketplace لمنتجات الطرف الثالث، ويستقبل AWS Trust and Safety تقارير الإساءة.
:::

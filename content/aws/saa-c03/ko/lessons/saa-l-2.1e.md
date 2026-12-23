---
id: saa-l-2.1e
exam: saa-c03
exam_version: "exam guide revision 1.1 (2026-10-29)"
objective_ids: [saa-2.1]
lang: ko
title: "다중 계층 설계, 캐싱, 엣지 가속 및 읽기 전용 복제본"
summary: "지연 시간, 최신성 및 잘못된 응답 공유 위험에 따라 엣지, 애플리케이션 또는 데이터베이스 읽기 경로를 선택합니다."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/AmazonCloudFront/latest/DeveloperGuide/understanding-the-cache-key.html
    title: "Understand the CloudFront cache key"
    checked: 2026-12-23
    expect: ["cache key", "query strings"]
  - url: https://docs.aws.amazon.com/AmazonCloudFront/latest/DeveloperGuide/using-managed-cache-policies.html
    title: "Use managed CloudFront cache policies"
    checked: 2026-12-23
    expect: ["cachingdisabled", "4135ea2d-6df8-44a3-9df3-4b5a84be39ad"]
  - url: https://docs.aws.amazon.com/AmazonCloudFront/latest/DeveloperGuide/understanding-how-origin-request-policies-and-cache-policies-work-together.html
    title: "How CloudFront origin request policies and cache policies work together"
    checked: 2026-12-23
    expect: ["origin request policy", "cache key"]
  - url: https://docs.aws.amazon.com/cli/latest/reference/cloudfront/get-cache-policy.html
    title: "AWS CLI reference: cloudfront get-cache-policy"
    checked: 2026-12-23
    expect: ["cachepolicyconfig", "minTTL"]
  - url: https://docs.aws.amazon.com/AmazonElastiCache/latest/dg/Strategies.html
    title: "Caching strategies for Memcached"
    checked: 2026-12-23
    expect: ["lazy loading", "write-through"]
  - url: https://docs.aws.amazon.com/AmazonRDS/latest/UserGuide/USER_ReadRepl.html
    title: "Working with Amazon RDS DB instance read replicas"
    checked: 2026-12-23
    expect: ["asynchronous", "read replica"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief 제품 출시로 스토어 읽기 경로가 과부하됩니다
한 소매업체가 제품 사진, 재고 추정치 및 로그인 주문 페이지를 단일 애플리케이션 계층으로 제공합니다. 글로벌 출시 이후 지연 시간이 늘고 데이터베이스 연결 풀이 가득 찼습니다. 변경 티켓은 결제 시 최신 재고를 유지하고 모든 주문 페이지를 해당 고객으로 제한하면서 공개 카탈로그 읽기를 더 빠르게 만들 것을 요구합니다.
:::

## 반복 요청이 작업을 공유할 위치를 선택하십시오

엣지 캐시는 오리진까지 가지 않고 사용자 가까이에서 객체를 반환할 수 있습니다. 버전이 포함된 공개 카탈로그 이미지는 적절한 캐시 정책과 오리진을 가진 CloudFront 동작에 배치하십시오. Amazon ElastiCache 같은 애플리케이션 캐시는 반복 백엔드 요청에서 데이터베이스 결과나 비용 큰 계산을 재사용할 수 있습니다. RDS DB 인스턴스 읽기 전용 복제본은 데이터베이스 사본에서 쿼리를 실행할 수 있습니다. 이 메커니즘들은 오리진에서 서로 다른 작업을 덜어 줍니다. 공개 HTTP 응답, 계산된 객체 또는 전체 쿼리 중 무엇을 재사용할지 확인하십시오.

| 요청 | 읽기 경로 | 최신성 또는 공유 결정 |
|---|---|---|
| 경로에 버전이 있는 카탈로그 이미지 | S3 오리진 CloudFront | 새 버전이 게시될 때까지 클라이언트가 동일한 바이트를 공유 가능 |
| 약간의 지연을 허용하는 공개 상품 세부 정보 | ElastiCache 애플리케이션 캐시 | 카탈로그 변경 후 무효화하거나 설정 TTL 만료 대기 |
| 많은 주문을 스캔하는 내부 보고서 | RDS 읽기 전용 복제본 | 보고서에 타임스탬프를 표시하고 복제 지연 허용 여부 확인 |
| 재고 확인 및 주문 생성 | 기본 트랜잭션 데이터 스토어 | 현재 재고 사용 및 예약을 원자적으로 기록 |
| 로그인한 고객의 주문 조회 | 인증된 애플리케이션 요청 | 애플리케이션에서 권한 부여 유지 및 캐싱 비활성화 동작 사용 |

독립 계층은 따로 확장할 수 있습니다. CloudFront가 이미지를 캐싱하면 소규모 앱 워커 플릿으로도 더 적은 요청을 처리할 수 있습니다. 내부 보고서는 라이터의 쿼리 용량을 공유하지 않고 읽기 전용 복제본에서 실행됩니다. 재고 예약 요청은 계속 트랜잭션 경로로 갑니다. 마지막 수량이 예약된 뒤에도 값이 남아 있을 수 있다면 캐시 읽기는 판매 결정의 나쁜 근거가 됩니다.

## CloudFront 캐시 키와 오리진 요청을 함께 설계하십시오

CloudFront 캐시 정책은 캐시 키에 포함되는 요청 값과 허용 객체 수명을 정의합니다. 오리진 요청 정책은 캐시 응답 구분에는 쓰지 않으면서 추가 값을 오리진으로 전달할 수 있습니다. 국가 쿼리 매개변수가 카탈로그 응답을 바꾼다면 해당 동작의 캐시 키에 포함하거나 국가별 경로를 분리하십시오. 마케팅 캠페인 매개변수가 페이지를 바꾸지 않는다면 키에서 제외해 동일한 데이터의 중복 저장을 피하십시오. 쿼리 문자열, 헤더 및 쿠키 선택을 실제 오리진 응답과 대조하십시오.

로그인 주문 상태는 캐싱이 비활성화된 동작을 쓰고 인증에 필요한 오리진 요청 처리를 구성하십시오. 캐싱 비활성화만으로 전달이 자동 구성되지는 않습니다. 동작의 오리진 요청 정책을 점검해 애플리케이션이 필요한 인증 정보를 실제로 받는지 확인하십시오. 보호된 경로가 의도한 동작을 쓰도록 경로 일치도 확인하십시오. 오리진이 프라이빗 응답을 반환하면 경로상의 다른 공유 캐시가 사용자 간 재사용하지 못하게 하십시오. 캐시 정책의 양수 최소 TTL은 오리진이 캐싱 금지를 요청해도 CloudFront가 캐싱하게 만들 수 있습니다.

AWS는 관리형 [CachingDisabled 정책](https://docs.aws.amazon.com/AmazonCloudFront/latest/DeveloperGuide/using-managed-cache-policies.html#managed-cache-policy-caching-disabled)의 ID를 문서화합니다. 읽기 전용 [get-cache-policy 명령](https://docs.aws.amazon.com/cli/latest/reference/cloudfront/get-cache-policy.html)으로 실제 벤더 정책을 점검하십시오. 정책 읽기 권한이 있는 AWS CLI v2 자격 증명을 사용하십시오.

```bash
aws cloudfront get-cache-policy --id 4135ea2d-6df8-44a3-9df3-4b5a84be39ad \
  --query 'CachePolicy.CachePolicyConfig.{Name:Name,MinimumTTL:MinTTL,DefaultTTL:DefaultTTL,MaximumTTL:MaxTTL}' \
  --output json
```

이 정책의 세 TTL 값은 모두 0입니다. 실제 정책 ID와 대상 오리진을 확인하려면 배포 동작 구성을 별도로 점검하십시오. 샌드박스에서 같은 CloudFront 배포를 통해 버전 지정 카탈로그 자산을 반복 요청하고 엣지 캐시 상태와 오리진 요청 수를 비교하십시오. 서로 다른 위치를 거칠 때는 오리진 로그나 지표가 두 번째 관찰 근거가 됩니다. 두 합성 사용자로 주문 페이지를 점검해 각자 자신의 레코드만 받고 타인의 샘플 주문 요청은 거부되는지 확인하십시오. 공유 연습 로그에는 인증 헤더나 쿠키 값을 남기지 마십시오.

## 콜드 애플리케이션 캐시의 비용을 제한하십시오

[ElastiCache Memcached 캐싱 가이드](https://docs.aws.amazon.com/AmazonElastiCache/latest/dg/Strategies.html)는 지연 로딩(lazy loading) 의사코드 예제를 제공합니다. 이 조정 예제는 시장과 ID로 공개 상품 텍스트를 조회합니다. 캐시 수명은 공개 카탈로그 최신성 요구 사항에 맞춰 조정할 학습 값입니다. 어떤 항목을 공개 공유할 수 있는지 애플리케이션이 이미 결정했다고 가정합니다.

```text
key = "catalog:" + market + ":" + product_id
record = cache.get(key)
if record is missing:
    record = catalog_database.read_public_product(market, product_id)
    if record exists:
        cache.set(key, record, ttl_seconds=120)
return record
```

캐시 미스는 캐시 조회와 데이터베이스 쿼리 비용을 모두 유발하며 캐시 쓰기가 더해질 수 있습니다. TTL 안에 상품이 두 번 이상 요청되는 일이 드물면 재사용 효과가 작습니다. 노드 교체나 새 키 버전 출시 시 콜드 캐시는 많은 미스를 발생시킵니다. 동시 데이터베이스 읽기를 제한하고 인기 카탈로그 전체가 같은 순간에 만료되지 않도록 하십시오. 상품 설명이 바뀔 때 캐시 레코드를 업데이트하거나 무효화하고 짧은 실패가 무엇을 뜻하는지 정의하십시오. 무효화가 절대 실패하지 않는다고 가정하지 말고 타이머와 관측 가능한 미스율을 포함하십시오.

자주 요청되는 상품 하나와 드물게 요청되는 상품 하나를 테스트하십시오. 먼저 빈 학습 캐시로 각각 읽고 반복 읽기 후 데이터베이스 쿼리 수를 비교하십시오. 그런 다음 원본에서 인기 상품 설명을 변경하고 캐시 잔여 수명과 업데이트 또는 무효화 후 응답을 점검하십시오. 비즈니스가 2분 지연을 허용하면 설정 TTL과 나머지 응답 경로가 그 창을 충족하는지 추정할 수 있습니다. 시장마다 별도 키를 가질 수 있으므로 무효화할 때 두 시장을 모두 확인하십시오.

## 데이터베이스 쿼리 오프로딩 시 최신성을 보이게 유지하십시오

RDS DB 인스턴스 읽기 전용 복제본은 변경 사항을 비동기로 받습니다. 지연을 허용할 수 있는 보고서 및 읽기에 사용하십시오. 방금 주문을 제출한 고객은 다른 읽기가 복제본으로 가더라도 즉시 확인을 보려면 라이터에서 읽어야 할 수 있습니다. 복제 지연과 사용자에게 보이는 레코드의 경과 시간을 추적하십시오. 대시보드에는 새로 고침 타임스탬프를 표시하고 최대 허용 지연을 정의해 초과 시 보고서 지연이나 타임스탬프가 찍힌 마지막 결과 표시 같은 대응을 선택하십시오.

성공적인 성능 변경은 지연 시간과 정확성을 모두 보고해야 합니다. 샌드박스 롤아웃 전후의 오리진 요청 수, 앱 캐시 적중률, 데이터베이스 쓰기 지연 시간 및 읽기 전용 복제본 지연을 기록하십시오. 그런 다음 상품 하나를 업데이트하고 합성 주문을 넣으면서 공개 카탈로그, 로그인 주문 페이지 및 보고서를 관찰해 어느 계층이 각 요청을 처리했고 변경이 언제 보였는지 설명할 수 있게 하십시오.

:::exam-lens 최신성 요구 사항을 응답 계층에 맞추십시오
CloudFront는 재사용 가능한 HTTP 응답의 오리진 왕복을 줄이고, ElastiCache는 앱 내 반복 계산이나 쿼리를 피하며, RDS 읽기 전용 복제본은 비동기 복제본에서 읽기 쿼리를 처리합니다. 최신 재고 결정에는 쓰기 경로를 사용하고 개인화된 동작은 공개 캐싱과 별도로 검증하십시오.
:::

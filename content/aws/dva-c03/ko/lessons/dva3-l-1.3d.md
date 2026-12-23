---
id: dva3-l-1.3d
exam: dva-c03
exam_version: DVA-C03, in use beginning 2026-12-01
objective_ids:
- dva3-1.3
lang: ko
title: Amazon ElastiCache와 DynamoDB Accelerator를 활용한 캐싱 전략
summary: 지연 로딩, 쓰기 시 캐시(write-through), TTL 전략, ElastiCache 엔진, DynamoDB용 DAX, AWS에서 캐싱이 쓰이는 그 밖의 위치를 다룹니다.
sources:
- url: https://docs.aws.amazon.com/AmazonElastiCache/latest/dg/Strategies.html
  title: Caching strategies (Amazon ElastiCache)
  checked: 2026-12-13
  expect:
  - lazy loading
  - write-through
- url: https://docs.aws.amazon.com/amazondynamodb/latest/developerguide/DAX.html
  title: In-memory acceleration with DynamoDB Accelerator (DAX)
  checked: 2026-12-13
  expect:
  - dax
  - microsecond
- url: https://docs.aws.amazon.com/apigateway/latest/developerguide/api-gateway-caching.html
  title: Cache settings for REST APIs in API Gateway
  checked: 2026-12-13
  expect:
  - cache
  - ttl
---

:::brief 읽기 집약적 카탈로그 쿼리가 프로모션 중 DB CPU를 급증시켰습니다
뉴스 사이트는 인기 기사 2,000개를 분당 수천 번 데이터베이스에서 읽습니다. 데이터베이스 CPU는 80%에 이르렀고 페이지 응답 시간은 두 배가 되었습니다. 편집자들은 오탈자를 고쳐도 이전 본문이 한 시간 동안 계속 보인다고 불만을 제기합니다. 캐시는 부하를 해결하겠지만, 잘못된 전략은 오래된 데이터, 재시작 후의 콜드 캐시, 아무도 읽지 않는 기사로 가득 찬 캐시를 가져옵니다. 이 레슨에서는 캐싱 전략과 서비스를 고릅니다.
:::

## Amazon ElastiCache와 DynamoDB Accelerator(DAX) 비교하기

### 캐시가 필요한 이유

**캐시**는 자주 읽는 데이터를 애플리케이션 가까이의 빠른 메모리에 보관합니다. 데이터베이스의 읽기 부하를 줄이고, 지연 시간을 밀리초에서 마이크로초나 1밀리초 미만으로 낮추며, 비용도 줄입니다. 대신 **데이터가 오래될 수 있음**(캐시가 데이터베이스와 다를 수 있음)과 움직이는 부품이 늘어나는 비용을 치러야 합니다. 캐싱은 자주 읽히고, 거의 바뀌지 않으며, 잠시 낡은 데이터도 허용되는 데이터에 가장 잘 맞습니다.

### Amazon ElastiCache

Amazon ElastiCache는 관리형 인메모리 데이터 저장소입니다. **Valkey**와 **Redis OSS** 호환 엔진, 그리고 **Memcached**를 지원합니다. 시험 관점에서 보면 다음과 같습니다.

| | Redis OSS / Valkey | Memcached |
|---|---|---|
| 데이터 구조 | 문자열, 해시, 리스트, 집합, 정렬 집합, 스트림 | 단순 키-값 |
| 영속성과 복제 | 지원(복제본, 다중 AZ 장애 조치, 스냅샷) | 지원하지 않음 |
| 멀티 스레드 | 핵심 특징은 아님 | 지원하며 코어 전반으로 확장됨 |
| 일반적인 용도 | 세션, 리더보드, 펍/서브, 풍부한 캐싱 | 단순하고 대규모인 객체 캐시 |

복제, 자동 장애 조치, 백업, 또는 정렬 집합 같은 데이터 구조가 필요하다면 Redis 호환 엔진을 고르십시오. 수평으로 분할된 단순한 객체 캐시만 필요하다면 Memcached로 충분합니다. ElastiCache는 VPC 안에 있습니다. 클라이언트는 클러스터 엔드포인트로 연결하며, 보안 그룹이 애플리케이션의 접속을 허용해야 합니다.

### 캐싱 전략

ElastiCache 문서는 다음 전략을 설명합니다.

1. **지연 로딩**(캐시 우선 패턴이라고도 합니다): 애플리케이션이 먼저 캐시를 확인합니다. **적중**하면 값을 반환합니다. **미스**가 나면 데이터베이스를 읽고, 값을 캐시에 쓴 뒤 반환합니다. 요청된 데이터만 캐시에 들어가며, 캐시가 실패해도 애플리케이션이 데이터베이스로 대신 가므로 버틸 수 있습니다. 단점은 첫 요청이 느리다는 것(미스는 세 번의 이동이 필요합니다)과, 데이터베이스가 바뀌어도 캐시를 갱신하는 주체가 없으므로 데이터가 오래될 수 있다는 것입니다.
2. **쓰기 시 캐시(write-through)**: 애플리케이션이 데이터베이스에 쓸 때마다 캐시에도 씁니다. 두 저장소 쓰기가 모두 성공하면 두 저장소를 맞출 수 있습니다. 데이터베이스와 캐시 쓰기 사이에 장애가 나면 오래되거나 누락된 캐시 데이터가 남을 수 있습니다. 한쪽 쓰기가 실패하면 키를 무효화하거나 복구합니다. 단점은 쓰기가 느려진다는 것, 아무도 읽지 않을 수 있는 데이터가 많이 들어간다는 것, 그리고 새로 만들었거나 재시작한 캐시 노드는 쓰기가 일어나기 전까지 비어 있다는 것입니다. 그래서 보통 지연 로딩과 함께 씁니다.
3. **TTL**(수명 시간) 추가: 캐시된 모든 항목은 정해진 시간이 지나면 만료됩니다. 지연 로딩과 함께 쓰면 오래된 데이터의 기간을 제한합니다. 캐시가 무효화되지 않더라도, TTL이 지나면 항목이 새로 고쳐지기 때문입니다. TTL은 오래된 데이터를 얼마나 허용할 수 있는지에 따라 정합니다(가격은 초 단위, 기사 본문은 시간 단위).

자주 쓰는 조합은 지연 로딩과 TTL에, 애플리케이션이 데이터를 갱신할 때 명시적인 **무효화**(키 삭제)를 더하는 것입니다. 수천 개의 키가 같은 순간에 만료되어 데이터베이스에 **썬더링 허드**(thundering herd)를 일으키지 않도록 TTL에 지터(무작위 편차)를 넣으십시오.

### DynamoDB Accelerator(DAX)

**DAX**는 **DynamoDB를 위해 만들어진** 완전 관리형 인메모리 캐시입니다. 애플리케이션과 DynamoDB 사이에 놓이며, 초당 수백만 건의 요청에서도 최종 일관성 읽기를 **마이크로초** 단위로 제공합니다. API 호환성이 있어서, DynamoDB 클라이언트를 DAX 클라이언트로 바꾸고 같은 호출을 그대로 유지하면 됩니다. **항목 캐시**(`GetItem`과 `BatchGetItem`용)와 **쿼리 캐시**(`Query`와 `Scan` 결과용)를 가집니다. 쓰기는 DAX를 거쳐 DynamoDB로 전달됩니다(쓰기 시 캐시 동작). 강한 일관성 읽기와 트랜잭션 읽기는 캐시를 우회하여 DynamoDB로 갑니다. DAX는 쓰기 중심 워크로드나 강한 일관성이 필요한 애플리케이션에는 도움이 되지 않습니다. 관계형 데이터베이스나 임의의 계산 결과를 캐싱하려면 대신 ElastiCache를 쓰십시오.

### AWS의 그 밖의 캐시

- **API Gateway** 캐싱(REST API): 요청을 키로 삼아 TTL을 두는, 스테이지별 캐시입니다. 백엔드 호출을 피하게 해 줍니다.
- **Amazon CloudFront**: 캐시 키와 TTL을 기준으로, 사용자와 가까운 엣지 로케이션에 콘텐츠를 캐싱합니다(최적화 레슨 참고).
- **애플리케이션 수준 캐시**: 설정처럼 작고 거의 바뀌지 않는 데이터를 위한 로컬 프로세스 내 맵입니다. 각 인스턴스가 자기 사본을 갖는다는 한계가 있습니다. Lambda에서는 핸들러 바깥의 변수가 실행 환경마다 쓰이는 캐시 역할을 합니다.
- **정적 자산용 Amazon S3와 CloudFront**.

**사용자별 데이터를 공유 키 아래에 캐싱하기.** 한 사용자가 다른 사용자의 데이터를 보게 됩니다. 키에 사용자나 테넌트를 포함하십시오.

## cache-aside, write-through, TTL 무효화 패턴 적용하기

TTL과 무효화를 갖춘 지연 로딩을 구현해 보겠습니다. 예시는 ElastiCache 엔드포인트에 Python용 `redis` 클라이언트를 사용합니다.

```python
import json, random
import redis                      # works with Valkey and Redis OSS engines

cache = redis.Redis(host="articles.abc123.use1.cache.amazonaws.com",
                    port=6379, ssl=True, decode_responses=True)

BASE_TTL = 3600

def get_article(article_id: str) -> dict:
    key = f"article:{article_id}"
    cached = cache.get(key)
    if cached:                                   # hit
        return json.loads(cached)
    article = load_from_database(article_id)     # miss: read the source of truth
    ttl = BASE_TTL + random.randint(0, 300)      # jitter avoids synchronized expiry
    cache.setex(key, ttl, json.dumps(article))
    return article

def update_article(article_id: str, data: dict) -> None:
    save_to_database(article_id, data)
    cache.delete(f"article:{article_id}")        # invalidate so editors see fixes at once
```

`update_article`이 키를 삭제하므로, 편집자의 오탈자 수정이 이제 바로 보입니다. 쓰기 시 캐시 방식을 선호한다면, 데이터베이스 쓰기 뒤의 삭제를 `cache.setex(f"article:{article_id}", BASE_TTL, json.dumps(data))`로 바꾸십시오.

클러스터를 만듭니다(장애 조치용 복제본이 있는 Redis 호환 복제 그룹입니다).

```bash
aws elasticache create-replication-group \
  --replication-group-id articles \
  --replication-group-description "article cache" \
  --engine valkey --cache-node-type cache.t4g.small \
  --num-cache-clusters 2 --automatic-failover-enabled \
  --transit-encryption-enabled --at-rest-encryption-enabled
```

DynamoDB 기반 제품 카탈로그라면, 대신 DAX 클러스터를 만들고 클라이언트 생성 부분만 바꾸면 됩니다. 예를 들어 Python에서 `amazondax` 패키지를 쓰면 다음과 같습니다.

```python
import amazondax
dax = amazondax.AmazonDaxClient.resource(endpoint_url="daxs://catalog.abc123.dax-clusters.eu-west-1.amazonaws.com")
table = dax.Table("Products")
item = table.get_item(Key={"sku": "A-100"})["Item"]   # served from the item cache when present
```

적용한 뒤에는 측정하십시오. 캐시 적중률, 퇴거 수, 데이터베이스 읽기 부하를 확인합니다. 적중률이 낮다면 TTL이 너무 짧거나, 키가 너무 세분화되어 있거나, 작업 집합이 메모리에 들어가지 않는다는 뜻입니다.

:::predict 최소한의 코드 변경으로 DynamoDB 카탈로그의 마이크로초 읽기 지연을 원할 때 가장 적합한 캐시는 무엇입니까?
DynamoDB 전용 API 호환 인메모리 캐시인 DynamoDB Accelerator(DAX)입니다.
:::

:::warning 자주 변하는 강력 일관성 데이터를 무작정 캐싱하지 않기
- **무효화 계획이 없음.** TTL이 끝날 때까지 사용자가 오래된 데이터를 봅니다. 쓰기 시 키를 삭제하거나 갱신하고, 업무에서 허용하는 범위에 맞는 TTL을 고르십시오.
- **TTL 없이 캐싱하기.** 캐시가 오래되고 쓰이지 않는 데이터로 가득 차, 유용한 키가 밀려납니다.
- **많은 키에 같은 TTL 주기.** 대량 만료가 데이터베이스에 부하 급증을 일으킵니다. 지터를 추가하십시오.
- **강한 일관성 읽기에 DAX 쓰기.** 그 읽기는 캐시를 우회하므로 얻는 것이 없습니다.
- **캐시를 유일한 사본으로 쓰기.** 캐시는 언제든 버릴 수 있습니다. 데이터베이스가 계속 원본이어야 합니다.
- **ElastiCache를 애플리케이션의 네트워크 경로 밖에 두기.** ElastiCache는 VPC 전용입니다. Lambda 함수가 이에 접근하려면 VPC 안에 있고 경로가 있어야 합니다.
:::

:::exam-lens DynamoDB 마이크로초 읽기에 DAX 대 ElastiCache 선택하기
- 명시된 요구 사항(최신성, 쓰기 비용, 캐시 실패에 대한 복원력)에 따라 지연 로딩, 쓰기 시 캐시, TTL을 고를 수 있어야 합니다.
- 읽기가 많고 최종 일관성으로 충분한 DynamoDB 접근에는 DAX를, 다른 데이터베이스나 더 풍부한 구조에는 ElastiCache를 고르십시오.
- 복제, 영속성, 데이터 타입이 필요한지에 따라 Redis 호환 엔진과 Memcached 중 하나를 고를 수 있어야 합니다.
- API Gateway나 CloudFront 캐싱이 백엔드 부하를 어디서 줄이는지 알아볼 수 있어야 합니다.
- 오래된 데이터, 콜드 캐시, 썬더링 허드 문제를 알아챌 수 있어야 합니다.

핵심 요약:

- 캐시는 최신성을 대가로 속도와 데이터베이스 부하 완화를 얻습니다.
- 지연 로딩은 요청이 있을 때 캐시를 채웁니다. 쓰기 시 캐시는 쓰기 비용을 치르며 캐시를 최신으로 유지합니다. TTL은 오래된 데이터의 기간을 제한합니다.
- ElastiCache는 Valkey와 Redis OSS 호환 엔진, 그리고 Memcached를 제공합니다. DAX는 DynamoDB 전용이며 API 호환이 되는 캐시입니다.
- 강한 일관성 읽기는 DAX를 우회합니다.
- 쓰기 시 무효화하고, TTL에 지터를 넣고, 캐시 키를 올바르게 설계하십시오.
:::

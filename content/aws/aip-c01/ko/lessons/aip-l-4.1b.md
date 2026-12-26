---
id: aip-l-4.1b
exam: aip-c01
exam_version: exam guide AIP-C01 (no version number or date shown on the guide pages read)
objective_ids:
- aip-4.1
lang: ko
title: '비용 추적과 할당: 추론 프로필, Provisioned Throughput, 서비스 티어'
summary: 애플리케이션 추론 프로필과 비용 할당 태그로 Bedrock 지출을 귀속하고, 태깅 모범 사례를 적용하며, Provisioned Throughput 규모를 산정하고, 서비스 티어를 선택하는 방법을 설명합니다.
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/cost-mgmt-application-inference-profiles.html
  title: Application inference profiles
  checked: 2026-12-06
  expect:
  - cost allocation tags
  - aggregated billed dollars
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/cost-mgmt-best-practices.html
  title: Best practices for cost attribution
  checked: 2026-12-06
  expect:
  - low-cardinality keys
  - shared client wrapper
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/inference-profiles.html
  title: Set up a model invocation resource using inference profiles
  checked: 2026-12-06
  expect:
  - predefined in Amazon Bedrock
  - Application inference profiles
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/prov-throughput.html
  title: Increase model invocation capacity with Provisioned Throughput in Amazon Bedrock
  checked: 2026-12-06
  expect:
  - Model Units
  - commitment term
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/service-tiers-inference.html
  title: Service tiers for optimizing performance and cost
  checked: 2026-12-06
  expect:
  - Reserved Tier
  - where ResolvedServiceTier shows the actual tier
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
---

:::brief 시나리오
엔터프라이즈 플랫폼 그룹은 재무, 법무, 고객 지원 팀을 위해 Amazon Bedrock에서 공유 생성형 AI 서비스를 운영합니다. 재무팀은 월간 Bedrock 청구서가 구분 없는 하나의 합계로만 표시되어 부서별 비용 재청구(chargeback)가 불가능하다고 지적합니다. 한편 팀마다 요청 태깅이 일관되지 않고, 한 개발자는 실수로 고객 이메일 주소를 세션 태그에 넣었습니다. 플랫폼 아키텍트는 Provisioned Throughput이나 Reserved 서비스 티어로 고정 용량을 예약할 시점과, 백그라운드 작업을 Flex 티어로 보낼 시점을 결정해야 합니다. 정확한 비용 할당, 중앙 집중식 태깅 거버넌스, 워크로드에 맞는 용량 티어를 구현해야 합니다.
:::

## 알아야 할 핵심 내용

### 시스템 정의 추론 프로필과 애플리케이션 추론 프로필

Amazon Bedrock의 추론 프로필은 기반 모델과, 요청을 라우팅할 수 있는 하나 이상의 AWS 리전을 정의합니다. Bedrock은 두 가지 유형을 제공합니다.

- **교차 리전(시스템 정의) 추론 프로필.** 용량과 가용성을 위해 여러 리전에 걸쳐 있는, AWS가 관리하는 사전 정의 프로필입니다.
- **애플리케이션 추론 프로필(AIP).** 한 리전의 모델(리전별 기반 모델 참조) 또는 여러 리전에 걸친 모델(시스템 정의 교차 리전 추론 프로필 참조)의 비용과 사용량 지표를 추적하기 위해 사용자가 만드는 리소스입니다.

`InvokeModel`, `InvokeModelWithResponseStream`, `Converse`, `ConverseStream`, 지식 기반 생성 및 파싱, 모델 평가 작업, Prompt Management, Bedrock Flows에서는 `modelId`에 추론 프로필 ARN을 전달할 수 있습니다. 청구 금액은 항상 추론 프로필을 호출하는 리전의 모델 가격으로 계산됩니다.

### 애플리케이션 추론 프로필로 비용 할당하기

애플리케이션 추론 프로필을 사용하면 `bedrock-runtime` 워크로드(`InvokeModel`, `Converse`, `Chat Completions`)에 AWS 비용 할당 태그를 붙일 수 있으므로, 청구된 금액이 사용 유형별로 하루 단위 세분성으로 AWS Cost Explorer와 AWS Cost and Usage Reports(기존 CUR 및 CUR 2.0)에 반영됩니다. AIP를 만들고 태그를 붙인 뒤에는 AWS Billing and Cost Management 콘솔의 비용 할당 태그에서 해당 태그 키를 활성화해야 합니다. 활성화는 소급 적용되지 않으며, 보고서에 태그가 나타나기까지 최대 24시간이 걸릴 수 있습니다.

AIP에 관한 두 가지 중요한 아키텍처 제약을 주의하세요.

- **API 호환성.** 애플리케이션 추론 프로필은 두 엔드포인트(`bedrock-runtime` 또는 `bedrock-mantle`) 모두에서 `Responses` 및 `Chat Completions` API가 지원하지 않습니다. 이 API에 AIP를 전달하면 HTTP 400 오류로 실패합니다. 대신 `bedrock-mantle`의 프로젝트를 사용하거나, IAM 주체 귀속과 요청별 메타데이터 태깅을 사용하세요. 시스템, 지역, 글로벌 추론 프로필은 이 API들에서 정상적으로 작동합니다.
- **프로필 증식.** 각 AIP는 특정 모델 하나에 연결되므로, 모델, 팀, 태그 집합의 고유한 조합마다 별도의 프로필이 필요합니다. 새 모델 버전이 출시되면 프로필 수가 늘어납니다. AWS는 유연성을 위해 프로젝트를 권장하며, AIP에는 사용자 단위가 아니라 팀이나 비용 센터 단위로 태그를 붙이고, 사용자 단위 청구에는 IAM 주체 귀속을, 프롬프트별 토큰 수에는 요청 메타데이터를 함께 쓰도록 권장합니다.

### 비용 귀속 모범 사례

여러 팀에 걸쳐 정확하게 비용을 재청구하려면, 각 메커니즘을 올바른 질문에 맞추고 태그를 중앙에서 강제해야 합니다.

- **올바른 신호 선택.** 청구서에서 사용자별 또는 팀별 금액에는 IAM 주체 귀속을, 애플리케이션별 금액에는 AIP(`bedrock-runtime`) 또는 프로젝트와 워크스페이스(`bedrock-mantle`)를, 프롬프트별 토큰 수에는 모델 호출 로그와 함께 쓰는 요청별 메타데이터 태깅을 사용하세요. 기본 청구 태그와 호출 로그 메타데이터를 결합하고, 로그 기반 요율 추정치는 주기적으로 CUR과 대조하세요.
- **낮은 카디널리티 태그 설계.** 리소스 태그와 IAM 주체 태그는 `team`, `environment`(`production`, `staging`, `development`), `feature`, `application`, `costCenter`처럼 안정적이고 통제된 어휘의 키에만 사용하세요. 세션 ID, 트레이스 ID, 실험 ID 같은 높은 카디널리티 값은 `requestMetadata`에만 넣어 비용 할당 태그 공간을 부풀리지 않도록 하세요.
- **공유 게이트웨이에서 태그 강제.** `requestMetadata`와 세션 태그는 선택 사항이며 Bedrock은 태그 없는 호출을 거부하지 않으므로, 공유 클라이언트 래퍼나 LLM 게이트웨이 안에서 태그를 주입하세요. SCP나 IAM 정책으로 Bedrock에 대한 직접 접근을 잠가서 모든 트래픽이 게이트웨이를 거치도록 하세요. 게이트웨이가 사용자나 테넌트마다 `RoleSessionName` 또는 세션 태그로 IAM 역할을 다시 가정한다면, AWS STS 속도 할당량에 걸리지 않도록 STS 자격 증명을 세션 수명 동안 캐시하세요.
- **민감한 데이터 보호와 한도 준수.** PII(예: 이메일 주소), 자격 증명, 규제 대상 데이터는 `requestMetadata`(호출 로그에 기록됨)나 세션 태그(CUR 2.0에 나타남)에 절대 넣지 마세요. 대신 해시 처리된 내부 사용자 ID를 사용하세요. 한도 내에서 사용하세요. `requestMetadata`는 요청당 16개 항목(키와 값 각각 256자)이고, IAM 주체에는 최대 50개 태그를 붙일 수 있습니다.

### Provisioned Throughput과 온디맨드 용량 비교

Provisioned Throughput은 모델 유닛(MU) 단위로 측정되는 전용 모델 용량을 예약합니다. 각 MU는 선택한 모델에 대해 분당 입력 토큰 수와 분당 출력 토큰 수의 특정 처리량을 보장합니다. 비용은 모델, MU 수, 약정 기간에 따라 시간 단위로 청구됩니다.

- **약정 없음.** 언제든 Provisioned Throughput을 삭제할 수 있으며, 가장 높은 시간당 요율을 냅니다.
- **1개월 또는 6개월.** 약정 기간이 끝날 때까지 삭제할 수 없으며, 기간이 길수록 시간당 할인이 커집니다.

Provisioned Throughput 리소스를 삭제할 때까지 청구는 계속됩니다. 용량 보장을 위해 Provisioned Throughput이 선택 사항인 기본 모델과 달리, 사용자 지정 모델은 추론을 실행하려면 Provisioned Throughput이 필요합니다(요금은 사용자 지정의 기반이 된 기본 모델과 같은 시간당 요금). 또한 추론 프로필은 Provisioned Throughput을 지원하지 않습니다. 재무적으로 보면, Provisioned Throughput은 지속적이고 안정적인 토큰 사용으로 MU가 충분히 바쁠 때만 온디맨드보다 유리합니다. 할인된 고정 시간당 요금이 같은 양의 토큰당 온디맨드 지출보다 낮아져야 하기 때문입니다. 버스트성이나 사용률이 낮은 워크로드에서는 유휴 MU 때문에 손해를 봅니다.

### Bedrock 서비스 티어로 비용과 가용성 최적화하기

Amazon Bedrock은 선택 요청 매개변수인 `service_tier`(`Converse`에서는 `serviceTier`)로 제어되는 네 가지 서비스 티어를 제공합니다.

- **Reserved 티어.** 스로틀링을 전혀 허용하지 않는 미션 크리티컬 워크로드를 위해, 99.5% 가동률 목표로 별도의 우선순위 용량을 예약합니다. 1개월 또는 3개월 약정에 대해 1K TPM 단위로 월별 청구되며(최소 입력 100,000 TPM, 출력 10,000 TPM. 등록하거나 삭제하려면 AWS 계정 팀에 문의), 예약 상한을 넘는 트래픽은 Standard 티어로 자동 넘어갑니다. 프롬프트 캐싱이 활성화되면, CloudWatch의 `InputTokenCount`와 `CacheWriteInputTokens`를 합산하여 Reserved 입력 TPM 규모를 산정하세요.
- **Priority 티어.** 사전 예약 없이 표준 온디맨드보다 높은 가격을 내고 가장 빠른 응답 시간을 제공하며, Standard와 Flex보다 요청을 앞에 둡니다.
- **Standard 티어(`default`).** 일상적으로 일관된 성능을 제공하며, `service_tier`를 생략하거나 `"default"`로 설정하면 요청을 처리합니다.
- **Flex 티어.** 모델 평가, 문서 요약, 비동기 에이전트 워크플로처럼 처리 시간이 길어도 괜찮은 워크로드에 가격 할인을 제공합니다.

`priority`, `default`, `flex`를 사용하는 요청은 모델의 온디맨드 할당량을 공유하지만, `reserved` 용량은 별도의 할당을 가집니다. API 응답, CloudTrail 이벤트, CloudWatch 지표(`ModelId`, `ServiceTier`, `ResolvedServiceTier`)에서 각 요청을 실제로 어떤 티어가 처리했는지 확인할 수 있습니다.

## 실무 작동 방식

중앙 게이트웨이 래퍼는 태그가 붙은 애플리케이션 추론 프로필 ARN을 대상으로 지정하여 `bedrock-runtime`에서 일관된 팀 귀속을 강제합니다. 개인 정보 없이 낮은 카디널리티와 높은 카디널리티의 `requestMetadata`를 찍고, 워크로드 클래스별로 `serviceTier`를 선택합니다.

```python
import boto3

AIP_ARN = "arn:aws:bedrock:us-east-1:111122223333:inference-profile/my-team-profile"
bedrock_runtime = boto3.client("bedrock-runtime", region_name="us-east-1")


def invoke_governed(prompt_text, team_name, trace_id, workload_priority="default"):
    # Valid serviceTier values: reserved, priority, default, flex
    response = bedrock_runtime.converse(
        modelId=AIP_ARN,
        messages=[{"role": "user", "content": [{"text": prompt_text}]}],
        serviceTier={"type": workload_priority},
        requestMetadata={
            "team": team_name,
            "environment": "production",
            "trace_id": trace_id,
        },
    )
    return {
        "text": response["output"]["message"]["content"][0]["text"],
        "usage": response["usage"],
        "served_tier": response.get("serviceTier"),
    }


summary = invoke_governed(
    prompt_text="Summarize quarterly compliance ticket trends.",
    team_name="risk-analytics",
    trace_id="trace-88412",
    workload_priority="flex",
)
print(summary["usage"], summary["served_tier"])
```

애플리케이션 추론 프로필은 팀별 일일 청구 금액을 Cost Explorer와 CUR 2.0에 전달하고, `requestMetadata`는 `trace_id`를 호출 로그에 보내 Cost Explorer의 태그 카디널리티를 오염시키지 않으면서 호출별 디버깅과 비용 모델링을 가능하게 합니다.

### Bedrock 용량 및 비용 귀속 옵션 비교

| 옵션 | 청구 및 약정 | 할당량 동작 | 가장 적합한 용도 |
|---|---|---|---|
| Standard 티어(`default`) | 토큰당 과금, 약정 없음 | 온디맨드 할당량 공유 | 일상적인 대화형 작업과 정기 작업 |
| Flex 티어(`flex`) | 토큰당 할인 요금, 약정 없음 | 온디맨드 할당량 공유 | 지연 시간에 여유가 있는 요약, 평가, 에이전트 |
| Priority 티어(`priority`) | 토큰당 프리미엄 요금, 약정 없음 | 온디맨드 할당량 공유 | 최우선 순위가 필요한 고객 대면 버스트 |
| Reserved 티어(`reserved`) | 1K TPM당 월별 요금, 1개월 또는 3개월 | 별도 예약. Standard로 넘침 | 99.5% 가동률 목표가 필요한 미션 크리티컬 앱 |
| Provisioned Throughput | MU당 시간별 요금, 약정 없음 / 1개월 / 6개월 | 전용 고정 MU 용량 | 지속적인 고사용률 트래픽 또는 사용자 지정 모델 |

:::predict 비용 할당 태그를 활성화한 뒤 팀의 월간 보고서에서 비용이 갑자기 증가했습니다. 하지만 태그는 어제 활성화했고 보고서는 지난달을 대상으로 합니다. 태그가 이전 비용을 다시 분류할 것으로 예상해야 합니까?
아니요. 태그 활성화는 소급 적용되지 않으며 Cost Explorer와 CUR에 표시되기까지 최대 24시간이 걸릴 수 있습니다. 이전 기간 기록은 그대로 두고 태그가 활성 상태인지 확인하십시오. 보고 지연이 지난 뒤 태그가 지정된 사용량을 평가하여 비용을 판단하십시오.
:::

:::warning 흔한 실수
- **`Responses`나 `Chat Completions`에 애플리케이션 추론 프로필 ARN을 전달하는 것.** 두 API는 어느 엔드포인트에서도 AIP를 HTTP 400으로 거부합니다. 대신 `bedrock-mantle`의 프로젝트나 IAM 주체 귀속을 사용하세요.
- **비용 할당 태그를 활성화한 뒤 과거 비용이 나타나기를 기다리는 것.** 태그 활성화는 절대 소급 적용되지 않으며, Cost Explorer와 CUR에 나타나기까지 최대 24시간이 걸립니다.
- **사용자 이메일이나 높은 카디널리티 트레이스 ID를 리소스 태그나 세션 태그에 넣는 것.** 이메일 주소는 PII를 CUR 2.0과 호출 로그에 노출시키고, 높은 카디널리티 태그는 청구 분석을 저하시킵니다. 해시 처리된 ID를 사용하고 트레이스 ID는 `requestMetadata`에 두세요.
- **프롬프트 캐싱이 활성화된 상태에서 Reserved 티어 TPM을 과소 산정하는 것.** 토큰 할당량 소모에는 `InputTokenCount`와 `CacheWriteInputTokens`가 모두 포함되므로, 예약 규모를 정하기 전에 두 CloudWatch 지표를 모두 합산해야 합니다.
- **Provisioned Throughput이 교차 리전 추론 프로필과 함께 작동한다고 가정하는 것.** 추론 프로필은 Provisioned Throughput을 지원하지 않으며, Provisioned Throughput은 명시적으로 삭제할 때까지 시간당 청구가 계속됩니다.
:::

:::exam-lens 시험 핵심 포인트
- 애플리케이션 추론 프로필(`InvokeModel` 및 `Converse`의 모델별 비용 할당 태그, 일일 CUR/Cost Explorer 금액 세분성)과 `requestMetadata`(호출 로그의 호출별 토큰 세분성, 16개 키 제한)를 구별하세요.
- 게이트웨이 귀속 모범 사례를 알아야 합니다. SCP/IAM 통제 뒤에 막힌 공유 래퍼에서 태그를 강제하고, STS 스로틀링을 피하기 위해 사용자별 STS 가정 역할 자격 증명을 캐시하세요.
- Provisioned Throughput(시간별 MU 청구, 약정 없음/1개월/6개월, 사용자 지정 모델에 필수)과 Reserved 서비스 티어(월별 TPM 청구, 최소 100K 입력/10K 출력, 1개월/3개월 약정, Standard로 자동 넘침)를 비교하세요.
- `service_tier` 옵션(`reserved`, `priority`, `default`, `flex`)을 이해하고, CloudWatch의 `ResolvedServiceTier`가 실제 실행 티어를 어떻게 추적하는지 알아야 합니다.
:::

## 요약

- 애플리케이션 추론 프로필은 `InvokeModel`과 `Converse`에서 단일 리전 또는 교차 리전 모델에 비용 할당 태그를 붙이며, 일일 집계 금액을 Cost Explorer와 CUR 2.0에 전달합니다.
- 효과적인 거버넌스는 낮은 카디널리티의 청구 태그와, 개인 정보 없이 공유 래퍼나 게이트웨이에서 중앙 집중식으로 찍는 높은 카디널리티 `requestMetadata`를 결합합니다.
- Provisioned Throughput은 안정적인 워크로드와 사용자 지정 모델을 위해 모델 유닛 용량을 보장하며, 삭제할 때까지 시간당 청구됩니다.
- 서비스 티어를 사용하면 워크로드가 공유 온디맨드 할당량에서 가격과 우선순위를 맞바꾸거나(`priority`, `default`, `flex`), 전용 TPM을 예약하고 Standard로 자동 넘어가게 할 수 있습니다(`reserved`).

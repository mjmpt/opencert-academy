---
id: aip-l-4.3b
exam: aip-c01
exam_version: exam guide AIP-C01 (no version number or date shown on the guide pages read)
objective_ids:
- aip-4.3
lang: ko
title: '에이전트 관찰: CloudWatch 지표, AgentCore 텔레메트리, 트레이스, EventBridge'
summary: Amazon Bedrock Agents CloudWatch 지표, InvokeAgent 트레이스, Amazon Bedrock AgentCore OpenTelemetry 텔레메트리, EventBridge 작업 이벤트를 통해 에이전트를 관찰하고
  디버그하는 방법을 설명합니다.
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/monitoring-agents-cw-metrics.html
  title: Monitor Amazon Bedrock Agents using CloudWatch Metrics
  checked: 2026-12-06
  expect:
  - Time-to-first-token metric
  - Amazon Bedrock Agents
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/agents-test.html
  title: Test and troubleshoot agent behavior
  checked: 2026-12-06
  expect:
  - calling PrepareAgent
  - working draft
- url: https://docs.aws.amazon.com/bedrock-agentcore/latest/devguide/observability.html
  title: Observability, audit logging, and tracing for your agents
  checked: 2026-12-06
  expect:
  - AgentCore Observability
  - CloudTrail data event logging
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/monitoring-eventbridge.html
  title: Monitor Amazon Bedrock job state changes using Amazon EventBridge
  checked: 2026-12-06
  expect:
  - Model customization jobs
  - Batch inference jobs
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
내부 IT 서비스 데스크는 Knowledge Base에서 티켓 이력을 조회하고 액션 그룹을 통해 복구 API를 호출하는 다단계 에이전트를 운영합니다. 사용자들은 일부 요청이 평소보다 세 배 느리거나 워크플로 중간에 멈춘다고 보고하지만, 팀은 CloudWatch에서 에이전트 지표를 전혀 볼 수 없습니다. 같은 팀은 야간 배치 추론과 모델 사용자 지정 작업도 운영하는데, 오케스트레이션 Lambda가 `GetModelInvocationJob`을 몇 초마다 폴링하여 계속 API 속도 제한에 걸립니다. 누락된 에이전트 지표를 고치고, 트레이스로 단계별 에이전트 추론을 검사하고, AgentCore 워크로드의 관찰 가능성을 정렬하고, 작업 폴링을 EventBridge로 대체해야 합니다.
:::

## 알아야 할 핵심 내용

### Amazon Bedrock Agents의 CloudWatch 지표

Amazon Bedrock Agents는 `AWS/Bedrock/Agents` 네임스페이스 아래 런타임 지표를 게시합니다. 핵심 지표는 두 그룹으로 나뉩니다.

- **에이전트 요청 지표.** `InvocationCount`, `TotalTime`(밀리초 단위 서버 처리 시간), `TTFT`(밀리초 단위 첫 토큰까지의 시간, `invokeAgent` 또는 `invokeInlineAgent`에서 스트리밍이 활성화된 경우 게시됨), `InvocationThrottles`, `InvocationClientErrors`, `InvocationServerErrors`.
- **기반 FM 지표.** `ModelLatency`, `ModelInvocationCount`, `ModelInvocationThrottles`, `ModelInvocationClientErrors`, `ModelInvocationServerErrors`, `InputTokenCount`, `outputTokenCount`. `TotalTime`을 `ModelLatency`와 분리하면, 지연이 기반 모델 내부에서 생기는지 아니면 오케스트레이션, 액션 그룹, 지식 기반 호출 내부에서 생기는지 알 수 있습니다.

이 지표들은 세 가지 차원 조합으로 나눠 볼 수 있습니다. `Operation`(`InvokeAgent`, `InvokeInlineAgent`), `Operation, ModelId`, `Operation, AgentAliasArn, ModelId`입니다. 지표가 CloudWatch에 나타나지 않으면 에이전트의 IAM 서비스 역할을 확인하세요. 이 역할은 `cloudwatch:namespace`를 `AWS/Bedrock/Agents`로 제한하는 문자열 조건과 함께 `cloudwatch:PutMetricData`를 허용해야 합니다. 또한 스로틀된 요청과 기타 호출 오류는 `InvocationCount` 및 오류 시리즈에서 호출이나 오류로 집계되지 않는다는 점에 유의하세요. 서비스 개선을 위해 CloudWatch가 수집된 데이터를 사용하지 않기를 원하는 조직은 AI 서비스 옵트아웃 정책을 구성할 수 있습니다.

### 에이전트 테스트와 오케스트레이션 트레이스 읽기

기존 Amazon Bedrock Agents를 유지 관리할 때는(AWS가 기존 사용자의 Amazon Bedrock Agents Classic을 유지 관리 모드로 전환했고, 새로운 코드 정의 에이전트에는 Amazon Bedrock AgentCore와 함께 Strands Agents SDK를 권장한다는 점에 유의하세요), 변경 사항이 작업 초안(`DRAFT` 버전)에 저장됩니다. 콘솔이나 API로 편집 내용을 테스트하기 전에 `PrepareAgent`를 호출하여 작업 초안을 패키징하거나(콘솔에서는 Prepare 선택), `GetAgent`로 `preparedAt`을 확인하여 테스트에 최신 구성이 반영되었는지 검증해야 합니다.

프로그래밍 방식으로 테스트하려면 AWS SDK를 통해 `InvokeAgent`를 호출하세요(AWS CLI는 `InvokeAgent`를 지원하지 않음). `agentId`, `agentAliasId`(`DRAFT` 버전을 대상으로 하려면 `TSTALIASID`, 또는 정적 스냅샷 버전을 가리키는 운영 별칭), `sessionId`(영숫자 2~100자), `inputText`를 전달합니다. `enableTrace`를 `True`로 설정하면 응답 이벤트 스트림에 단계별 `trace` 객체가 반환되며, 여기에는 프롬프트, 추론 설정, 오케스트레이션 추론, 액션 그룹 호출, 지식 기반 조회가 나타납니다.

디버깅에 도움이 되는 `InvokeAgent`의 추가 메커니즘이 두 가지 있습니다.

- **스트리밍과 가드레일.** `streamFinalResponse`를 `True`로 설정한 `streamingConfigurations`를 전달하면 `chunk` 이벤트(`bytes`와 지식 기반이 조회된 경우 `citations`)가 스트리밍됩니다. 가드레일이 연결되어 있으면 스트리밍 출력은 가드레일 문자 간격(기본 50자)으로 도착하며, 에이전트 실행 역할에는 `bedrock:InvokeModelWithResponseStream`이 필요합니다.
- **제어 반환과 구성 요소 격리.** 액션 그룹이 Lambda 실행기 대신 제어 반환(return of control)을 사용하면, `InvokeAgent`는 `returnControl` 안에 `invocationId`와 `invocationInputs`(`ApiInvocationInput` 또는 `FunctionInvocationInput`)를 담은 `ReturnControlPayload`를 반환하므로, 예측된 매개변수를 직접 테스트할 수 있습니다. 작업 초안에서는 개별 액션 그룹이나 지식 기반을 `Enabled`와 `Disabled` 사이에서 전환(그 후 다시 준비)하여, 결함 있는 통합을 격리할 수도 있습니다.

### Amazon Bedrock AgentCore 관찰 가능성과 감사 로깅

Amazon Bedrock AgentCore에서 만들어 배포한 에이전트의 관찰 가능성은 세 가지 축으로 구성됩니다.

- **추적과 텔레메트리.** AgentCore Observability는 에이전트 실행 경로의 모든 단계를 시각화하므로, 중간 출력을 감사하고 병목이나 실패 지점을 정확히 찾아낼 수 있습니다. 텔레메트리는 표준화된 OpenTelemetry(OTEL) 호환 형식으로 내보내므로, 기존 관찰 가능성 스택과 깔끔하게 통합됩니다.
- **지표와 모니터링.** 기본적으로 AgentCore는 에이전트, 게이트웨이 리소스, 메모리 리소스에 대해 내장 지표(세션 수, 지연 시간, 기간, 토큰 사용량, 오류율)를 내보내며, 메타데이터 태깅과 필터링을 지원합니다. 메모리 리소스는 활성화된 경우 스팬과 로그 데이터도 내보낼 수 있으며, 에이전트 코드를 계측하여 사용자 지정 스팬 지표와 로그를 수집할 수도 있습니다. 모든 지표, 스팬, 로그는 Amazon CloudWatch에 저장되며, AgentCore 관찰 가능성 페이지, CloudWatch 콘솔(트레이스 시각화와 오류 분석이 포함된 에이전트 런타임 관찰 가능성 대시보드 포함), AWS CLI 또는 SDK에서 볼 수 있습니다.
- **감사 로깅.** AWS CloudTrail은 지원되는 AgentCore 기능의 서비스 API 활동을 기록합니다. 구체적으로는 AgentCore Gateway(선택적 CloudTrail 데이터 이벤트 로깅 포함)와 Agent Registry이며, 각 작업을 누가 언제 호출했는지 기록합니다.

### Amazon EventBridge로 이벤트 기반 모니터링하기

CloudWatch 지표와 트레이스는 동기식 에이전트 호출을 다루지만, **모델 사용자 지정 작업**과 **배치 추론 작업** 같은 비동기 Bedrock 작업은 최선 노력 방식으로 거의 실시간에 가깝게 상태 변경 이벤트를 Amazon EventBridge에 내보냅니다. EventBridge를 통해 AWS 서비스 이벤트를 받는 데는 이벤트 비용이 들지 않으며, `GetModelCustomizationJob`과 `GetModelInvocationJob`에 대한 폴링 루프를 없애 줍니다. 이는 API 속도 제한 스로틀링을 막고 불필요한 컴퓨팅 오버헤드를 줄입니다. EventBridge 규칙은 작업 완료나 실패 알림을 경보, 평가 트리거, 후처리 함수 같은 하류 워크플로로 바로 라우팅할 수 있습니다.

| 관찰 도구 | 대상 워크로드 | 수집되는 데이터 | 주된 이점 |
|---|---|---|---|
| `AWS/Bedrock/Agents` 지표 | Bedrock Agents(`InvokeAgent`, `InvokeInlineAgent`) | `InvocationCount`, `TotalTime`, `TTFT`, `ModelLatency`, 토큰 수 | FM 지연 시간과 에이전트 오케스트레이션 오버헤드를 분리함 |
| `InvokeAgent` 트레이스 스트림 | Bedrock Agents 테스트 및 디버깅 | 단계별 `trace` 이벤트, `citations`, `returnControl` 페이로드 | 잘못된 추론, 프롬프트, 액션 그룹 입력을 정확히 찾아냄 |
| AgentCore Observability | AgentCore 에이전트, 게이트웨이, 메모리 | OpenTelemetry 스팬, 내장 지표, 로그, 런타임 대시보드 | 표준화된 OTEL 추적과 풍부한 메타데이터 필터링 |
| AWS CloudTrail(AgentCore) | AgentCore Gateway와 Agent Registry | 관리 및 Gateway 데이터 이벤트 API 감사 로그 | 게이트웨이나 레지스트리 API를 누가 언제 호출했는지 추적함 |
| Amazon EventBridge | 모델 사용자 지정 및 배치 추론 작업 | 거의 실시간 작업 상태 변경 이벤트 | `Get*` 폴링을 없애고 API 속도 제한을 막음 |

## 실무 작동 방식

팀은 먼저 누락된 `cloudwatch:PutMetricData` 권한을 에이전트의 IAM 서비스 역할에 추가합니다(조건 `"cloudwatch:namespace": "AWS/Bedrock/Agents"`로 범위 지정). 그러면 `InvocationCount`, `TotalTime`, `ModelLatency`가 CloudWatch에 나타나기 시작합니다. 다음으로 팀은 작업 초안을 준비하고 `preparedAt`을 확인한 뒤, `TSTALIASID`를 대상으로 `enableTrace=True`와 스트리밍을 활성화하여 `invoke_agent`를 호출하는 자동 진단 스크립트를 실행하여, 모든 추론 단계와 도구 호출을 검사합니다.

```python
import time
import boto3

agent_mgmt = boto3.client("bedrock-agent", region_name="us-east-1")
agent_rt = boto3.client("bedrock-agent-runtime", region_name="us-east-1")

agent_id = "my-agent-id"
prep = agent_mgmt.prepare_agent(agentId=agent_id)
agent_info = agent_mgmt.get_agent(agentId=agent_id)
print("Prepared at:", agent_info["agent"]["preparedAt"])

time.sleep(2)

response = agent_rt.invoke_agent(
    agentId=agent_id,
    agentAliasId="TSTALIASID",
    sessionId="diagSession001",
    inputText="Check open tickets for order 1042 and explain next steps.",
    enableTrace=True,
    streamingConfigurations={"streamFinalResponse": True},
)

for event in response["completion"]:
    if "trace" in event:
        print("TRACE:", event["trace"])
    if "chunk" in event:
        text = event["chunk"]["bytes"].decode("utf-8")
        print("CHUNK:", text)
    if "returnControl" in event:
        print("RETURN_CONTROL:", event["returnControl"])
```

트레이스 출력에서 에이전트가 복구 액션 그룹을 호출하기 전에 지식 기반을 두 번 호출한다는 사실이 드러나며, 이것이 `TotalTime`이 `ModelLatency`보다 긴 이유를 설명합니다. 마지막으로, 야간 배치 추론 작업에 대한 폴링 루프를 없애기 위해 팀은 Bedrock 배치 추론 작업 상태 변경을 듣는 EventBridge 규칙을 구성하여, 작업이 끝나면 하류 알림이 자동으로 발생하게 합니다.

:::predict 에이전트 요청의 `TotalTime`은 길고 `ModelLatency`는 훨씬 짧습니다. 추적 기록에는 지식 기반 호출 두 건 뒤에 작업 그룹이 표시됩니다. 운영자는 어느 부분을 먼저 조사해야 합니까?
추적 기록에서 지식 기반 호출과 그 사이의 오케스트레이션 단계를 확인하십시오. `TotalTime`과 `ModelLatency`의 차이는 모델 추론 외부에서 소비된 시간을 나타냅니다. 기록된 호출을 기준으로 지연 시간을 구체적으로 측정할 수 있습니다.
:::

```oca-lab
{
  "id": "aip-c01-agent-trace-review-001",
  "type": "branch",
  "title": "에이전트 요청의 지연 위치 찾기",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "CloudWatch에서 TotalTime은 급증하지만 ModelLatency는 일정합니다. 모델을 바꾸기 전에 운영자가 수집해야 할 근거는 무엇입니까?",
      "choices": [
        {
          "label": "총 소요 시간만 보고 더 빠른 모델을 선택합니다.",
          "verdict": "avoid",
          "outcome": "모델을 바꾼 뒤에도 지연이 계속될 수 있습니다.",
          "explain": "추론 metric은 일정합니다. 총 소요 시간에는 모델 외부에서 수행되는 작업이 포함됩니다."
        },
        {
          "label": "영향을 받은 시간대의 느린 요청과 일반 요청 추적 기록을 비교합니다.",
          "verdict": "best",
          "outcome": "팀은 추론 전후 작업에 걸린 시간을 측정할 수 있습니다.",
          "explain": "차이에는 검색 및 작업 그룹이 포함될 수 있습니다. 추적 기록을 사용하면 어떤 단계가 바뀌었는지 좁힐 수 있습니다.",
          "next": "second"
        }
      ]
    },
    "second": {
      "prompt": "느린 추적 기록에서는 대부분의 시간이 inventory 작업 그룹을 기다리는 데 쓰입니다. 원인을 좁히려면 무엇을 확인해야 합니까?",
      "choices": [
        {
          "label": "영향을 받은 작업 호출을 inventory 서비스 로그와 대조하고 해당 호출 시간을 일반 호출과 비교합니다.",
          "verdict": "best",
          "outcome": "의존 서비스 담당자에게 조사할 구체적인 시간대와 작업이 전달됩니다.",
          "explain": "같은 요청을 대조하면 inventory 처리 지연과 오케스트레이션의 다른 지연을 구분할 수 있습니다."
        },
        {
          "label": "지식 기반에서 가져오는 구절 수를 늘립니다.",
          "verdict": "avoid",
          "outcome": "inventory 대기 원인은 여전히 확인되지 않습니다.",
          "explain": "이 추적 기록에서는 검색이 빠르게 완료되었습니다. 구절을 더 가져오면 관련 없는 단계만 바뀝니다."
        }
      ]
    }
  }
}
```

:::warning 흔한 실수
- **`PrepareAgent`를 호출하지 않고 에이전트 초안을 테스트하는 것.** 지시사항, 액션 그룹, 지식 기반의 편집은 에이전트를 준비하고 `preparedAt`을 확인하기 전까지 `TSTALIASID`에 반영되지 않습니다.
- **AWS CLI에서 `InvokeAgent`를 실행하려고 하는 것.** AWS CLI는 `InvokeAgent`를 지원하지 않습니다. AWS SDK(예: `boto3`)나 Amazon Bedrock 콘솔 테스트 창을 사용하세요.
- **에이전트 서비스 역할에 `cloudwatch:PutMetricData`를 빠뜨리는 것.** `AWS/Bedrock/Agents`로 조건을 건 권한이 없으면, 에이전트 런타임 지표가 CloudWatch에 채워지지 않습니다.
- **스트리밍을 활성화할 때 `bedrock:InvokeModelWithResponseStream`을 간과하는 것.** 스트리밍을 활성화해 만든 에이전트는 에이전트 실행 역할에 스트림 호출 권한이 필요합니다.
- **`GetModelInvocationJob`이나 `GetModelCustomizationJob`을 빠른 루프에서 폴링하는 것.** 폴링은 컴퓨팅을 낭비하고 API 속도 제한을 유발합니다. 대신 EventBridge 상태 변경 규칙을 사용하세요.
:::

:::exam-lens 시험 핵심 포인트
- `AWS/Bedrock/Agents`에서 `TotalTime`과 `ModelLatency`를 비교하고, 스트리밍이 활성화된 상태에서 `TTFT`를 확인하여 에이전트 병목을 분리하는 방법을 알아야 합니다.
- `PrepareAgent` + `GetAgent`(`preparedAt`) + `InvokeAgent`(`TSTALIASID`, `enableTrace`, `returnControl`) 작업 흐름과 AWS CLI의 제한을 기억하세요.
- AgentCore Observability의 세 축, 즉 OTEL 호환 추적, 에이전트/게이트웨이/메모리용 CloudWatch 지표 및 대시보드, AgentCore Gateway와 Agent Registry에 대한 CloudTrail 감사를 이해하세요.
- EventBridge가 `Get*` 폴링 없이 Amazon Bedrock 모델 사용자 지정 작업과 배치 추론 작업을 거의 실시간으로 모니터링한다는 점을 알아야 합니다.
:::

## 요약

- `AWS/Bedrock/Agents` 지표는 `Operation`, `ModelId`, `AgentAliasArn` 차원에 걸쳐 에이전트 호출, `TotalTime`, `TTFT`, `ModelLatency`, 스로틀, 토큰 수를 추적합니다.
- `InvokeAgent`(`enableTrace=True`)로 테스트하면, `PrepareAgent`가 `DRAFT`를 패키징한 뒤 단계별 오케스트레이션 트레이스, 지식 기반 인용, `ReturnControlPayload` 예측이 드러납니다.
- Amazon Bedrock AgentCore는 OpenTelemetry 호환 트레이스, CloudWatch 지표와 런타임 대시보드, Gateway와 Registry API에 대한 CloudTrail 감사 로그를 내보냅니다.
- Amazon EventBridge는 모델 사용자 지정 작업과 배치 추론 작업에 대해 거의 실시간 상태 변경 이벤트를 전달하여, 속도 제한이 걸리는 폴링을 없앱니다.

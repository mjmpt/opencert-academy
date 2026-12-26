---
id: dbmlp-l-2.8
exam: databricks-machine-learning-professional
exam_version: Exam published September 30, 2025; guide updated September 30, 2025
objective_ids:
- dbmlp-2.8
lang: ko
title: Inference 기록과 Serving 상태로 운영 문제 진단
summary: Prediction 품질 추세와 serving 인프라 문제를 구별하고 각 incident에 알맞은 근거를 사용합니다.
origin: ai-draft
sources:
- url: https://docs.databricks.com/aws/en/lakehouse-architecture/deployment-guide/observability
  title: Design observability strategy
  checked: '2026-12-19'
  expect:
  - Endpoint health
  - Inference tables
  - latency, and throughput
- url: https://docs.databricks.com/aws/en/machine-learning/model-serving/model-serving-requests-responses
  title: Log requests and responses on custom model serving endpoints
  checked: '2026-12-19'
  expect:
  - request and response
  - inference tables
- url: https://docs.databricks.com/aws/en/machine-learning/concepts/ml-lifecycle
  title: Machine learning lifecycle
  checked: '2026-12-19'
  expect:
  - ground truth
  - prediction quality metrics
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
소매 회사의 추천 endpoint는 사용 가능하지만 신상품 순위가 좋지 않다는 고객 불만이 늘었습니다. 동시에 별도 dashboard에는 판촉 기간에 요청 latency가 높게 표시됩니다. 모델 담당자는 prediction 품질 추세와 serving 인프라 문제를 구별하고 각 incident에 맞는 근거를 사용해야 합니다.
:::

## 알아야 할 내용
### Inference 기록은 모델이 받은 입력과 반환한 결과를 보여줌
Inference table은 모델 요청과 응답을 분석용으로 기록할 수 있습니다. 이 기록은 문제를 디버깅하고 모델 동작을 감시하며 나중에 실제 label이 도착한 뒤 평가하는 데 쓸 수 있습니다. 각 기록에 model version, 요청 시각, 필요한 입력, prediction을 식별할 정보가 포함되어야 합니다. 모니터링 또는 운영 목적이 없는 필드는 보관하지 않습니다.

Prediction과 실제 결과는 다른 데이터입니다. 모델이 오늘 확률 또는 순위 점수를 반환하고, 확인된 구매나 불만은 나중에 들어올 수 있습니다. 안정된 관측 ID와 명시적인 시간 정책으로 label을 원래 prediction에 다시 조인합니다. Label이 늦으면 측정 기간과 label coverage를 함께 보고합니다. Label 모집단이 바뀌면 품질 추세를 공정하게 비교하기 어렵습니다.

시간 및 선택한 feature slice별 추세를 분석합니다. 전체 품질 값은 신상품 범주나 고객 segment의 하락을 숨길 수 있습니다. Prediction task와 업무 결정에 맞는 measure를 선택합니다. Ranking에서는 추천 목표를 반영하는 ranking 또는 retrieval 지표를 사용합니다. Classification에서는 점수를 쓰는 방식에 따라 threshold 기반 및 확률 기반 metric을 고려합니다. 후보와 baseline은 평가 가능한 동일한 행에서 비교합니다.

### Endpoint 상태는 serving 시스템을 설명
Serving observability는 endpoint 가용성 및 상태, 호출 수, latency, 처리량, 사용 중인 모델 버전, error를 다룹니다. CPU 및 memory 사용량 같은 인프라 신호는 용량 문제의 원인을 설명하는 데 도움이 됩니다. 이 metric은 endpoint가 서비스 요구에 맞춰 안정적으로 요청을 처리하는지 답하지만 prediction이 계속 유용한지는 증명하지 않습니다.

사용자에게 tail latency가 중요하다면 평균과 별도로 latency percentile을 확인합니다. 과부하, 종속 서비스 실패, 잘못된 입력 payload를 구분하려면 요청량과 error를 latency와 함께 봅니다. 요청량이 안정적이면서 latency와 자원 사용이 함께 증가하면 용량 또는 모델 실행 문제가 의심됩니다. 자원 사용은 정상인데 error가 급증하면 요청 schema 또는 모델 적재 실패일 수 있습니다. 모델 weight를 바꾸기 전에 endpoint log와 배포 이력을 확인합니다.

세상이나 입력 데이터가 바뀌어 모델 품질이 떨어져도 endpoint는 정상일 수 있습니다. 반대로 통계상 모델 성능은 괜찮아도 serving endpoint가 사용할 수 없을 수 있습니다. 모델 품질 모니터링과 플랫폼 상태는 dashboard 및 alert 경로를 분리하고 incident 중에 서로 대조합니다. 이렇게 하면 실제 원인이 serving 용량 한도일 때 불필요한 재학습을 피할 수 있습니다.

### 모델 버전 전체의 생명주기 감시
Inference 기록에는 prediction을 만든 모델 버전을 식별할 정보가 있어야 합니다. 여러 버전으로 traffic을 나누면 각 버전을 분리해 분석합니다. Candidate 모델이 적은 traffic만 받는다면 해당 기록을 현재 모델의 비교 가능한 traffic과 비교합니다. 모든 버전을 합친 단순 평균은 후보의 회귀를 숨기거나 traffic mix 변화만으로 rollout이 좋아 보이게 할 수 있습니다.

Batch 모델은 pipeline이 입력 행을 읽고 prediction 결과를 관리되는 테이블에 씁니다. 나중에 조인할 수 있도록 run ID, model version, scoring 시각, 관측 key를 보존합니다. Online serving에서는 요청 및 응답 logging으로 inference table을 만들 수 있습니다. 입력에는 민감정보가 있을 수 있으므로 해당 테이블의 접근 제어와 보존 기간을 관리합니다. 성능 및 거버넌스 요구에 맞춰 기록 열을 최소화하거나 일부 표본만 수집해야 할 수 있습니다.

Ground truth를 사용할 수 없을 때 취할 방식을 정합니다. Input 및 prediction 분포 변화는 label보다 빠른 경고일 수 있지만 측정된 품질과 같지 않습니다. Product manager 또는 모델 담당자가 label을 기다리거나 별도 결과 feed를 써야 할 수 있습니다. 실제 결과 대신 예측 label을 사용하지 말고 품질 지표를 아직 사용할 수 없다고 표시합니다.

| 신호 | 근거 위치 | 운영상 해석 |
|---|---|---|
| Prediction 분포 | Inference table | 출력 변화가 있으므로 입력 및 버전 혼합을 조사 |
| Label 기반 품질 추세 | 결과와 조인한 inference table | 평가 집단에서 모델이 유용한 정도 |
| 요청 latency 및 처리량 | Serving invocation metric | 사용자 체감 속도와 용량 |
| Endpoint error 및 상태 | Serving endpoint telemetry | 가용성, 요청 실패 또는 배포 문제 |
| CPU 및 memory 사용량 | Serving 인프라 metric | 자원 압박 또는 비효율적 실행 |
| 모델 버전별 traffic | Endpoint 구성 및 inference 기록 | Rollout 및 후보 노출 효과 |

### 담당자가 명확한 증상에 경보 생성
Latency 초과 경보는 서비스 목표와 시간 구간을 사용해 짧은 잡음으로 불필요한 호출이 발생하지 않게 합니다. 모델 품질 경보에는 label이 충분히 쌓여야 하며 모델 버전과 모집단을 표시해야 합니다. Label이 오기 전에는 drift 경보가 도움이 될 수 있지만 데이터 및 모델 동작을 조사할 담당자에게 전달합니다. Threshold와 대응 절차를 문서화합니다.

경보가 발생하면 최신 배포, endpoint 구성, 요청량, error rate, model version을 확인합니다. 품질 변화에는 label coverage, 입력 완전성, 중요 slice를 확인합니다. 조치 담당이 platform operations, data engineering, model development 중 어디인지 결정합니다. 승인된 데이터 보존 정책을 따르면서 문제를 재현하는 데 필요한 요청 또는 run 참조를 보존합니다.

## 실제 적용
판촉 기간에 소매 endpoint의 p95 latency가 올라가고 traffic이 세 배가 됩니다. 운영팀은 endpoint 상태, 요청량, error, 자원 metric을 확인합니다. Endpoint는 사용 가능하지만 자원 압박과 latency가 함께 증가합니다. Serving 담당자가 scaling 구성과 workload 용량을 확인하도록 incident를 전달합니다. 재학습은 당장의 서비스 문제를 해결하지 않습니다.

별도로 모델 dashboard는 새 상품 범주의 추천 반응이 낮아졌음을 보여줍니다. 담당자는 inference table의 model version이 정확한지, outcome label이 충분히 성숙했는지, 비교 기간의 label coverage가 비슷한지 확인합니다. 해당 범주를 조사하고 일관된 평가 집합에서 candidate와 현재 버전을 비교합니다. 원인을 진단한 다음에만 데이터 수정 또는 재학습을 고려합니다.

```sql
SELECT
  model_version,
  date_trunc('DAY', request_time) AS scoring_day,
  COUNT(*) AS predictions,
  AVG(CASE WHEN purchased_within_7d THEN 1.0 ELSE 0.0 END) AS purchase_rate
FROM main.monitoring.recommendation_inference
WHERE label_available = true
GROUP BY model_version, date_trunc('DAY', request_time)
ORDER BY scoring_day DESC;
```

테이블과 열 이름은 설명용입니다. Production query에서는 실제 inference table schema와 label 성숙 정책을 사용합니다. 팀은 관측 결과가 있는 행만 metric에 들어가는지, 모델 버전 간 분모가 비교 가능한지 확인합니다.

Incident 검토 기록에는 endpoint 배포 버전, latency 추세, 요청 부하, 모델 품질 변화를 서로 구분해 남깁니다. 조치는 compute 구성 변경, endpoint rollback, feature 데이터 복구, 새 학습 후보 중 하나일 수 있습니다. 관측된 증상에 맞춰 선택하면 서비스 신뢰성과 모델 성능을 혼동하지 않습니다.

:::predict 배포 뒤 요청 지연 시간이 두 배가 됐습니다. 완료된 예측 중 정답으로 판정된 비율은 그대로지만 클라이언트 시간 초과는 세 배가 됐습니다. 트래픽 확대를 계속해도 될 만큼 점수가 그대로인가요?
확대를 멈추고 버전별 지연 시간과 시간 초과를 조사합니다. 품질 계산은 시간 초과된 요청을 제외하므로 사용자가 여전히 제때 예측을 받는다는 근거가 될 수 없습니다.
:::

:::warning 흔한 실수
- **Endpoint가 정상이면 모델도 정상이라고 봅니다.** Prediction 품질과 실제 결과를 따로 검토합니다.
- **낮은 metric을 endpoint 문제로만 취급합니다.** Endpoint telemetry와 모델 품질 근거를 각각 확인합니다.
- **Prediction을 ground truth로 사용합니다.** 실제 결과를 조인하고 label 성숙도와 coverage를 표시합니다.
- **Serving 중인 여러 버전을 한데 집계합니다.** 기록에 model version을 보존하고 버전별 비교를 합니다.
- **작거나 오래된 label 표본으로 경보를 보냅니다.** 품질 경보에 데이터 충분성과 refresh 검사를 포함합니다.
- **불필요한 민감 요청 필드를 기록합니다.** Inference table의 입력을 최소화하고 접근 및 보존을 관리합니다.
:::

:::exam-lens 시험 초점
- 모델 품질 추세를 serving 상태 및 인프라 metric과 구별합니다.
- Prediction 분석과 추후 결과 평가에 inference table을 사용합니다.
- Latency, 요청량, error rate, CPU, memory를 endpoint 신호로 해석합니다.
- 시간, model version, 관련 feature별로 모니터링을 나눕니다.
- Label coverage, 데이터량, threshold, 담당자를 반영해 alert 규칙을 설계합니다.
:::

## 요약
- Inference 기록은 예측 분석과 나중의 label 기반 평가를 지원합니다.
- Prediction 및 outcome label을 구별하고 성숙한 결과만 품질 평가에 사용합니다.
- Endpoint 상태와 모델 유용성은 각각 별도의 근거로 판단합니다.
- 버전별 트래픽과 inference 기록을 연결해 후보 동작을 파악합니다.
- Alert는 충분한 데이터와 명확한 소유자 및 대응 절차를 가져야 합니다.

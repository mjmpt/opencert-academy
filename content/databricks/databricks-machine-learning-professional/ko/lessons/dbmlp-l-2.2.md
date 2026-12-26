---
id: dbmlp-l-2.2
exam: databricks-machine-learning-professional
exam_version: Exam published September 30, 2025; guide updated September 30, 2025
objective_ids:
- dbmlp-2.2
lang: ko
title: ML 함수와 통합 pipeline 테스트
summary: 단위 및 통합 테스트를 적절한 단계에 배치하고 feature 생성부터 inference까지 경계를 점검합니다.
origin: ai-draft
sources:
- url: https://docs.databricks.com/aws/en/machine-learning/mlops/mlops-workflow
  title: MLOps workflows on Databricks
  checked: '2026-12-19'
  expect:
  - unit and integration tests
  - feature engineering, model training, inference, and monitoring
- url: https://docs.databricks.com/aws/en/machine-learning/mlops/mlops-stacks
  title: 'MLOps Stacks: model development process as code'
  checked: '2026-12-19'
  expect:
  - unit tests and integration tests
  - isolated staging Databricks workspace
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
물류 회사가 배송 지연 모델에서 사용하는 feature 변환을 변경했습니다. 표본으로 실행한 notebook은 성공하지만 missing value, 학습 데이터 형식, endpoint 입력 호환성, 예약 job 동작을 검사하지 않습니다. 이후 production 실행에서 하루치 전체 batch를 읽은 뒤 실패할 수 있습니다. ML engineer는 국소 로직 오류를 빠르게 찾는 test와 release 전에 시스템 경계를 확인하는 integration check를 추가해야 합니다.
:::

## 알아야 할 내용
### Unit test는 함수나 작은 구성요소를 분리
Unit test는 알려진 입력과 기대 출력에 대해 작은 code 단위를 검사합니다. ML pipeline에는 날짜 parsing, feature 계산, schema 검증, threshold 선택, prediction response 형식화 같은 함수가 있을 수 있습니다. Unit test는 빠르고 결정적이어야 합니다. 작은 fixture로 충분하다면 production 데이터, 실시간 endpoint, 전체 cluster에 의존하지 않습니다.

함수 계약에 중요한 정상 및 경계 사례를 시험합니다. 날짜 feature는 월말을 검사할 수 있습니다. Categorical encoder는 처음 보는 범주를 입력할 수 있습니다. Threshold 함수는 경계 바로 아래, 정확히 같은 값, 바로 위 값을 시험합니다. Schema validator는 필수 열이 누락된 경우를 확인합니다. 같은 분기만 반복해서 실행하는 평범한 입력 여러 개보다 이런 사례가 유용합니다.

Production 로직은 import해 test할 수 있는 함수에 둡니다. 모든 변환이 긴 notebook cell에 들어 있으면 test는 notebook 전체를 실행하거나 code를 복사해야 합니다. 모듈 함수는 그 결합을 줄입니다. Notebook과 job이 같은 package 함수를 호출하고 test는 이를 직접 import할 수 있습니다. 모듈과 notebook은 배포 task와 같은 dependency version을 사용해야 합니다.

### Integration test는 구성요소 경계를 확인
Integration test는 여러 구성요소가 함께 동작하는지 확인합니다. ML system에는 feature engineering, training, model evaluation, model registration, deployment, inference, monitoring이 들어갈 수 있습니다. 변경의 영향을 받는 구성요소와 그 사이 interface를 확인합니다. Feature 변환 변경은 생성된 schema와 모델의 training input을 검사해야 할 수 있습니다. Model hyperparameter 변경은 변경하지 않은 feature pipeline을 다시 확인하는 대신 training, evaluation, deployment 경계를 검사할 수 있습니다.

Integration test에는 현실적인 환경이 필요하지만 매번 production 규모의 데이터가 필요한 것은 아닙니다. Staging workspace에서 관리된 table 접근, job 구성, model registration, 소규모 또는 대표 데이터에 대한 endpoint를 검사할 수 있습니다. 임시 endpoint는 요청 및 응답 형식을 검증합니다. Serving 용량이나 latency에 영향을 주는 변경에는 전체 부하 test가 필요할 수 있습니다. 실패 영향, 비용, 시험할 동작에 따라 환경의 충실도를 정합니다.

Test 환경에서 production 전에 권한 및 설정 문제를 찾아냅니다. Unit test만으로 service principal이 Unity Catalog table을 읽거나 endpoint를 배포할 수 있음을 증명할 수 없습니다. 실제 배포에 사용하는 identity로 integration test를 수행하면 그 권한을 확인할 수 있습니다. Test 산출물은 staging catalog 또는 임시 경로에 격리해 정리 작업이 production 자산을 건드리지 않게 합니다.

### 생명주기 단계에 맞춰 test 배치
개발자는 code를 바꿀 때 빠른 unit test를 실행하고 pull request를 열 때 CI에서도 반복 실행할 수 있습니다. Integration test는 필요한 project resource를 test 환경에 배포할 수 있을 때 수행합니다. Staging은 runtime, dependency version, 데이터 접근 방식, endpoint 구성 등 중요한 면에서 production과 비슷해야 합니다. 완전히 똑같이 만드는 비용이 크다면 test가 확인하는 동작과 확인하지 않는 동작을 문서화합니다.

Production monitoring은 사전 test를 대체하지 않습니다. 실제 환경의 동작을 관찰해 test가 예상하지 못한 데이터나 workload 변화를 찾습니다. 그래도 알려진 회귀는 release 전 게이트에서 잡아야 합니다. 반대로 test가 production 데이터의 안정성을 보장하지는 않습니다. 배포 후에도 monitoring과 alert를 유지합니다.

변경의 영향에 맞는 test를 선택합니다. Feature 정의 변경은 과거 training 및 online serving에 영향을 줄 수 있습니다. Model parameter 변경은 평가와 rollout 결정에 영향을 줄 수 있습니다. Endpoint request schema 변경은 client integration에 영향을 줍니다. Dashboard 서식만 바뀌면 재학습할 필요가 없을 수 있습니다. 영향 지도를 만들면 필요한 검사를 건너뛰지 않고 비용이 큰 모든 구성요소를 불필요하게 다시 만들지도 않습니다.

| Test 유형 | 일반 대상 | 적절한 위치 | 주요 한계 |
|---|---|---|---|
| Unit | 함수 또는 변환 하나 | 개발 및 pull request CI | Workspace 권한이나 서비스 연동은 증명하지 못함 |
| Integration | 연결된 pipeline 구성요소 | 격리된 staging 환경 | 데이터 또는 traffic 규모가 작을 수 있음 |
| End-to-end smoke | 배포 모델의 요청 및 응답 | 배포 후 staging | 소수 요청은 용량을 증명하지 못함 |
| Load | 부하 중 처리량, latency, error | 전용 test 시간 또는 staging | 비용이 들고 공유 test 자원에 영향을 줄 수 있음 |
| Production monitoring | 실제 데이터, endpoint, 품질 추세 | Production | 노출이 시작된 뒤 동작을 감지 |

### 단언을 관찰 가능하고 실행 가능하게 작성
유용한 test에는 분명한 기대값과 실패 메시지가 있습니다. Feature 출력에서는 필수 열 및 형식, 행 수, null 처리, key 고유성을 단언합니다. Model evaluation에서는 metric이 존재하고 의도한 label과 prediction 열에서 계산됐는지 검사합니다. Threshold는 실패를 숨기기 위해 임의로 넣지 말고 합의된 release 기준을 반영합니다. Deployment에서는 endpoint 준비 상태와 대표 요청을 확인하고 반환된 schema와 값을 살펴봅니다.

민감정보 없이 동작을 확인할 수 있으면 작고 synthetic한 fixture를 사용합니다. 실제 데이터의 특성이 중요하면 승인된 staging 데이터셋을 골라 접근을 제한합니다. 무작위 작업을 test할 때는 고정 seed나 결정적 입력을 사용합니다. 정확한 숫자 일치가 적절하지 않은 경우 문서화된 허용 오차를 단언합니다. Interface 일부가 아닌 자동 생성 ID 같은 부수 속성에 기대지 않습니다.

Code revision, 환경, test 결과, 관련 model version을 기록합니다. Pipeline 실패 시 어느 단계에서 무엇을 기대했는지 알아야 합니다. “pipeline 통과” 하나만 기록하는 것보다 feature 계산, model 평가, deployment, inference 중 어디에서 성공 또는 실패했는지 단계별 결과가 더 유용합니다.

## 실제 적용
물류팀은 feature 로직을 Python package로 분리합니다. Unit test는 고정 event timestamp를 가진 작은 레코드로 rolling delivery-delay feature를 확인하고 빈 이력 및 늦게 도착한 event도 포함합니다. Model 함수 test는 필수 입력 열 누락을 거부하고 올바른 형식의 prediction 열을 반환하는지 확인합니다. 이 검사는 개발 환경과 pull request CI에서 실행됩니다.

Unit test 통과 뒤 CI workflow는 격리된 staging workspace에 test target을 배포합니다. 작은 integration job은 staging feature table을 읽고 training set을 만들고 축소 후보를 적합시켜 holdout 행에서 평가한 뒤 staging catalog에 기록합니다. 이어 임시 endpoint에 배포하고 정상 및 잘못된 요청을 보냅니다. 정상 요청의 prediction과 잘못된 요청의 명확한 오류를 확인합니다.

```python
def test_delay_bucket_handles_missing_history():
    row = {"prior_delay_minutes": None}
    assert make_delay_bucket(row) == "no_history"


def test_prediction_input_contract_rejects_missing_column():
    with pytest.raises(ValueError, match="customer_id"):
        validate_inference_frame(pd.DataFrame({"order_id": [17]}))
```

Integration test는 staging catalog에만 쓰고 release workflow에 설정된 service principal과 같은 identity로 실행합니다. Test report에는 Git revision, runtime 구성, model URI, 평가 metric, endpoint 이름, 요청 결과를 포함합니다. Feature 변환을 바꾸면 feature 및 downstream training 검사를 실행합니다. 문서 오타만 고치면 모델을 재학습하지 않습니다. Test 계획은 모든 것을 다시 만드는 일괄 규칙이 아니라 dependency 영향에 연결합니다.

Production 전에 release 과정은 전체 staging report를 검토하고 승인된 model artifact 또는 production training job을 실제 승격 대상으로 확인합니다. 배포 후 monitoring은 데이터 품질, 모델 동작, endpoint error, latency를 검사합니다. 신호가 합의된 범위를 벗어나면 운영팀은 rollout을 멈추거나 통제된 rollback을 실행하면서 test 및 deployment 근거를 보존합니다.

:::predict 단위 테스트에서 `normalize_features`가 null 값을 처리한다고 확인했지만, 스테이징에서는 엔드포인트가 특성 키를 찾지 못해 요청이 거부됩니다. 빠진 테스트 경계는 무엇인가요?
격리된 스테이징 환경에서 설정된 특성 조회와 모델 시그니처를 거쳐 요청을 실행하는 통합 또는 엔드포인트 테스트를 추가합니다. 단위 테스트는 유지하되, 정체성, 권한, 스키마, 서빙 구성요소가 함께 동작한다는 근거로 사용하지 않습니다.
:::

### 사례 검토: 실패가 발생한 경계에서 시험하기

null 처리 단위 테스트는 하나의 결정론적 함수에 대한 유용한 근거입니다. 스테이징 실패는 다른 경계에 관한 것입니다. 요청 키를 받아들여야 하고, 서빙 정체성에는 조회 권한이 있어야 하며, 특성 결과는 모델 시그니처와 일치하고, 엔드포인트는 응답을 직렬화해야 합니다. 알려진 키와 기대 특성 값을 사용한 합성 고정 데이터를 만든 다음 스테이징에서 이 연결 과정을 시험합니다. 실패 위치를 좁힐 수 있도록 모델 URI, 스키마, 서빙 정체성, 응답 필드를 기록합니다.

통합 테스트가 실패하면 근거를 단계별로 나눕니다. 정확히 정규화된 키의 특성 행이 있는지 확인하고, 서빙 주체의 읽기 권한을 확인한 다음, 기록된 모델 시그니처와 특성 이름 및 자료형을 비교합니다. 고정 데이터를 프로덕션 테이블과 분리하고 시험 엔드포인트나 제어된 스테이징 리소스를 사용합니다. 통합 테스트 통과가 모델 품질을 입증하지는 않으므로 별도의 평가 게이트와 프로덕션 모니터링을 유지합니다. 마찬가지로 모델 품질 결과로 배포된 엔드포인트의 특성 조회 성공을 증명할 수 없습니다. 각 테스트에는 경계, 기대 결과, 관찰 가능한 근거를 명시해 성공 상태가 무엇을 뜻하는지 분명히 합니다.

:::warning 흔한 실수
- **Notebook 수준 test만 작성합니다.** 재사용 로직을 import할 수 있는 함수로 분리해 직접 test합니다.
- **Unit test로 서비스 연동이 된다고 주장합니다.** Staging에서 workspace 권한, table 접근, model 등록, endpoint를 확인합니다.
- **Production table을 test 임시 공간으로 씁니다.** 산출물을 분리하고 승인된 test 데이터를 사용합니다.
- **정상 경로만 검사합니다.** 관련된 누락, 형식 오류, 경계값, 중복, 지연 입력을 포함합니다.
- **모든 변경마다 비용 큰 단계를 다시 실행합니다.** 변경과 영향을 받는 구성요소를 연결해 검사합니다.
- **Test가 통과하면 production 품질도 보장된다고 봅니다.** 실제 데이터, 모델, endpoint 동작을 배포 후 계속 감시합니다.
:::

:::exam-lens 시험 초점
- 빠른 단위 test와 여러 구성요소를 잇는 integration test의 차이를 구별합니다.
- CI 및 staging 흐름에서 두 test를 적절한 위치에 둡니다.
- Feature engineering, training, evaluation, deployment, inference 경계를 확인합니다.
- 위험 및 시험할 동작에 따라 staging 충실도를 정합니다.
- 명시적인 단언과 test 근거로 release 결정을 뒷받침합니다.
:::

## 요약
- Unit test는 알려진 입력과 기대 출력으로 작고 결정적인 함수를 검사합니다.
- Integration test는 데이터, feature, 모델, 배포, inference 구성요소 간 상호작용을 검증합니다.
- Staging은 중요한 production 동작을 재현하면서 test 자산을 격리해야 합니다.
- 실행할 test는 code 또는 구성 변경의 영향을 받는 구성요소에 맞춥니다.
- Test log에는 revision, 환경, 모델, 기대 동작, 결과를 식별할 정보를 남깁니다.
- 실제 데이터와 traffic은 계속 바뀌므로 release 뒤 production monitoring이 필요합니다.

---
id: dbmlp-l-2.2c
exam: databricks-machine-learning-professional
exam_version: Exam published September 30, 2025; guide updated September 30, 2025
objective_ids:
- dbmlp-2.2
lang: ko
title: ML pipeline 경계 및 실패 동작 테스트
summary: Production에 배포하기 전에 schema, feature construction, prediction output, 실패 처리를 pipeline과 같은 interface로 검증합니다.
origin: ai-draft
sources:
- url: https://docs.databricks.com/aws/en/machine-learning/mlops/mlops-workflow
  title: MLOps workflow
  checked: '2026-12-19'
  expect:
  - unit tests
  - integration tests
- url: https://docs.databricks.com/aws/en/machine-learning/model-serving/model-serving-pre-deployment-validation
  title: Model Serving pre-deployment validation
  checked: '2026-12-19'
  expect:
  - validation
  - endpoint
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
재무 예측 pipeline은 feature 변환 unit test를 통과했지만 nightly job은 upstream 팀이 열 이름을 바꾼 뒤 필수 열 누락으로 실패했습니다. Model은 cached DataFrame을 쓰는 notebook test에서는 계속 통과했습니다. ML engineer는 예약 pipeline이 사용하는 동일한 interface로 입력 schema, feature 생성, prediction 출력, 실패 동작을 검사하는 경계 test를 추가해야 합니다.
:::

## 알아야 할 내용
### 경계는 구성요소가 데이터를 넘기는 지점
ML workflow는 ingestion, feature 계산, model scoring, 결과 기록을 연결합니다. 각 전달 지점에는 input 계약이 있습니다. 필수 열, data type, null 의미, key 고유성, timestamp 의미, 기대 output이 계약에 포함됩니다. 모델의 수학적 함수만 검사하면 handoff 호환성은 발견하지 못할 수 있습니다.

Unit test는 작은 함수를 분리해 통제 입력에서 동작을 확인합니다. 빠르고 정상값, 경계 상황, 잘못된 입력을 다뤄야 합니다. Feature transform unit test는 누락 범주가 올바르게 매핑되는지 또는 timestamp가 기대한 time zone으로 해석되는지 확인할 수 있습니다. Prediction unit test는 결과 dimension과 알려진 fixture를 검사할 수 있습니다. 가능한 경우 작고 synthetic한 fixture를 사용합니다.

Integration test는 연결된 구성요소를 함께 실행합니다. Feature pipeline의 열이 model에서 받아들여지는지, 저장한 모델이 load되는지, output writer가 기대 schema를 받는지 확인할 수 있습니다. Unit test보다 느리므로 모든 단위 사례를 반복하는 대신 현실적인 구성요소 경계를 검사합니다. End-to-end test는 전체 workflow의 대표 경로를 확인합니다.

### 계약과 실패 모드를 test
Schema test는 의도한 interface에 따라 누락, 추가, 호환되지 않는 field를 찾아야 합니다. 추가 field가 허용되는지 오류로 처리할지 정합니다. Nullable 값을 명시적으로 처리합니다. 숫자가 필요한 input 열이 string으로 바뀌면 의도적으로 정해 시험한 경우가 아니면 implicit cast에 맡기지 않습니다. 조용한 cast는 값을 바꾸거나 upstream 회귀를 숨길 수 있습니다.

Data quality 검사에는 key 제약과 시간 의미를 포함합니다. Point-in-time feature는 선택된 feature 값이 prediction timestamp에 이미 이용 가능했는지 시험합니다. Batch scoring pipeline은 각 entity에 기대한 수의 output이 생기는지, 중복 key가 결과 행을 예상치 못하게 늘리지 않는지 확인합니다. 늦게 도착하는 행이 정상이라면 pipeline이 결과를 어떻게 갱신하는지 정의합니다.

실패 처리도 interface의 일부입니다. 잘못된 데이터에 유용한 오류가 발생하는지, 일시적인 service 실패가 placeholder prediction을 조용히 내보내지 않는지 검사합니다. Retry 경계, 중복 처리, 해당되는 경우 output 멱등성을 확인합니다. Pipeline은 불완전한 출력을 성공한 전체 batch로 표시하면 안 됩니다. Secret 또는 불필요한 개인 데이터를 log에 남기지 않으면서 실패한 단계를 식별할 맥락을 기록합니다.

### Test 계층을 검증 범위별로 나누기
Static check 및 unit test는 cluster 실행 전에 오류를 잡을 수 있습니다. Integration test는 대표 환경에서 저장한 model과 의존 feature 로직을 검증합니다. Serving pre-deployment validation은 serving 구성의 준비 상태를 확인합니다. 그 어떤 검사도 production 데이터가 유효하거나 모델이 업무 outcome을 달성한다고 단독 증명하지 못합니다. Production monitoring도 계속 필요합니다.

Release할 것과 동일한 code 및 artifact를 사용합니다. Notebook 복사본으로 test하고 실제 deployment는 등록 model version을 load하면 검증에 빈틈이 생깁니다. Model version, dependency 환경, feature version, test fixture 또는 dataset snapshot을 기록합니다. 재현성이 있어야 이후 결과 변화가 code, data, 환경, model artifact 중 어디에서 비롯됐는지 찾을 수 있습니다.

| Test 계층 | 예시 단언 | 증명하지 못하는 점 |
|---|---|---|
| Unit | Fixture 입력에 예상 feature 값이 반환됨 | 다른 구성요소가 함수를 올바르게 호출하는지 |
| Integration | Feature output이 예상 schema로 저장 모델에 전달됨 | Production 분포가 정상인지 |
| End to end | Workflow가 입력 key마다 유효 결과 하나를 기록함 | 장기 업무 품질 |
| Pre-deployment | Serving 구성이 준비 검사를 통과함 | 사용자가 받는 예측이 정확한지 |
| Monitoring | Production metric이 기대 범위 내에 있음 | 희귀 실패를 모두 탐지했는지 |

## 실제 적용
Engineer는 production pipeline의 input schema부터 확인하고 변환 경계에 test를 작성합니다. Fixture에는 일반 entity, 누락된 선택 field, null 값, 처음 보는 category, feature 갱신 직전 timestamp를 둡니다. 각 입력에 기대 동작을 명시합니다. 이어 logging된 model을 load하고 feature output을 전달해 prediction count, schema, finite 값을 확인하는 integration test를 추가합니다.

```python
def test_scoring_contract(scoring_fn, feature_rows):
    result = scoring_fn(feature_rows)
    assert len(result) == len(feature_rows)
    assert "risk_score" in result.columns
    assert result["risk_score"].notna().all()

def test_missing_required_column_fails(scoring_fn, feature_rows):
    broken = feature_rows.drop(columns=["income"])
    try:
        scoring_fn(broken)
    except ValueError as exc:
        assert "income" in str(exc)
    else:
        raise AssertionError("Expected a schema error")
```

예시 code는 framework 및 model signature에 맞춰야 합니다. 중요한 동작은 필수 field가 없으면 그럴듯하지만 잘못된 score를 내는 대신 명확히 실패하는 것입니다. Engineer는 모든 변경에서 unit test를 돌리고 deployment 후보와 정확히 같은 artifact에 더 작은 integration suite를 실행합니다.

Workflow는 test 결과를 후보 version에 연결합니다. 실패하면 결과가 어느 경계와 fixture에서 발생했는지 표시하고 release pipeline은 배포 전에 멈춥니다. 배포 뒤 monitoring은 data freshness, schema 변화, serving 오류, 늦게 도착하는 model 품질을 감시합니다. Incident에서 검사하지 않았던 경계가 드러나면 해당 유형을 재현하는 regression test를 추가합니다.

### 사례: 점수 계약 실패 위치 찾기

야간 점수 계산 실행에서 입력보다 적은 행이 반환되기 시작합니다. 모델은 정상 로드되고 클러스터에 리소스 오류도 없으며, 남은 행을 기록했기 때문에 작업의 마지막 태스크는 성공으로 표시됩니다. 하지만 이 사실만으로 배치가 유효하다고 할 수는 없습니다. 운영자는 각 경계에서 원본 키 수, 특성 출력, 점수 출력 수를 비교한 다음 정확한 아티팩트와 특성 코드 버전을 확인합니다. 조사 결과 한 생산자가 선택 필드를 빈 문자열로 보내기 시작했습니다. 변환은 값을 존재하는 것으로 처리했지만 뒤이은 숫자 변환이 해당 행을 거부했습니다. 따라서 모델 예측 함수가 아니라 데이터 계약 경계에서 실패한 것입니다.

팀은 승인된 격리 경로에 원시 원본 값, 엔터티 키, 이벤트 타임스탬프, 거부 사유를 보존합니다. 계약에서 필드를 선택 항목으로 정의했는지, 빈 문자열과 null을 같은 의미로 취급해야 하는지, 유효한 값을 바꾸지 않고 변환을 명시할 수 있는지 확인합니다. 작은 단위 테스트에서 정상 숫자, null, 빈 문자열, 잘못된 텍스트, 경계값을 다룹니다. 이어 통합 테스트는 기록된 정확한 모델에 대표 변환 행을 넣어 출력 스키마, 유한 점수, 승인된 키마다 하나의 결과가 있는지 확인합니다. 거부된 점수를 기본값으로 대체하면 불완전한 결과가 완전해 보이므로 그렇게 하지 않습니다.

재시도 전에 소유자는 기록 작업이 멱등적인지, 부분 출력이 이미 있는지 확인합니다. 고정 입력 스냅샷에서 수정 사항을 시험한 다음 승인된 절차로 영향을 받은 키를 재처리합니다. 승인 수와 거부 수의 합을 원본 수와 대조하고, 중복 기록된 키가 없는지 확인하며, 수정된 값을 기대 고정 데이터와 비교합니다. 배포 기록에는 코드 개정, 모델 버전, 입력 스냅샷, 테스트 근거, 출력 위치를 연결합니다. 이 순서로 올바른 모델과 올바른 종단 간 배치를 구별하고 다음 검토자가 결정을 재현할 수 있게 합니다.

:::predict 점수 작업의 마지막 태스크는 성공이지만 기록된 행은 7,842개이고 입력 키는 8,000개입니다. 최신 생산자 변경 뒤 누락된 행 모두의 `income` 값이 빈 문자열입니다. 배치를 승인하기 전에 릴리스 소유자가 확인할 경계 근거는 무엇인가요?
원본, 특성, 승인, 거부 경계에서 키 수를 비교하고 원시 값과 거부 사유를 보존한 다음, 정확한 후보 아티팩트에서 null과 빈 문자열에 대한 선언된 계약을 테스트합니다. 기록 작업의 성공은 유지된 행이 기록되었다는 사실만 증명합니다.
:::

```oca-lab
{
  "id": "dbmlp-2-2c-score-contract",
  "type": "branch",
  "title": "점수 계약 불일치 분류",
  "start": "boundary",
  "nodes": {
    "boundary": {
      "prompt": "점수 실행에서 기록된 행은 7,842개이고 원본 키는 8,000개입니다. 누락 행의 income 값은 빈 문자열이고 모델 아티팩트는 정상 로드됩니다. 운영자가 먼저 확인할 것은 무엇인가요?",
      "choices": [
        {
          "label": "누락 점수를 모두 영으로 채우고 배치를 완료로 표시합니다",
          "verdict": "avoid",
          "outcome": "출력에 만들어낸 예측이 들어가고 실패 행이 숨겨집니다.",
          "explain": "빈 입력이 위험 점수 영을 뜻한다는 근거는 없습니다. 대체 결과를 만들기 전에 거부된 행을 보존하고 계약을 조사합니다."
        },
        {
          "label": "원본, 특성, 점수 경계의 키 수와 거부 기록을 비교하고 원시 값과 후보 버전을 보존합니다",
          "verdict": "best",
          "outcome": "불완전한 출력을 감추지 않고 실패 위치를 좁힙니다.",
          "explain": "기록 태스크 성공과 모델 로드 성공으로는 누락된 키 158개를 설명할 수 없습니다. 경계별 수치와 거부 상세 정보를 통해 데이터 계약을 직접 확인합니다.",
          "next": "repair"
        }
      ]
    },
    "repair": {
      "prompt": "계약에서는 income을 null로 허용하지만 최신 생산자는 빈 문자열을 보냅니다. 부분 기록이 이미 있을 수 있습니다. 수정은 어떻게 검증해야 할까요?",
      "choices": [
        {
          "label": "고정 스냅샷에서 빈 문자열 처리를 명시적으로 시험하고, 기록 작업의 멱등성을 확인한 다음 영향을 받은 키를 재처리하고 수와 값을 대조합니다",
          "verdict": "best",
          "outcome": "대상 수정의 완전성, 정확성, 중복 기록 여부를 검사합니다.",
          "explain": "테스트에서 null과 빈 문자열의 차이를 유지합니다. 범위를 제한한 재처리와 키 대조로 수정 경로가 의도대로 동작하는지 확인합니다."
        },
        {
          "label": "전체 배치를 즉시 재시도하고 마지막 행 수만 확인합니다",
          "verdict": "avoid",
          "outcome": "재시도하면 기존 행이 중복되거나 잘못된 변환이 남을 수 있습니다.",
          "explain": "부분 기록과 멱등성 동작이 확인되지 않았습니다. 행 수만으로 키 고유성이나 점수 정확성을 증명할 수 없습니다."
        }
      ]
    }
  }
}
```

:::warning 흔한 실수
- **Model estimator만 test합니다.** Preprocessing, feature 전달, output 기록도 검사합니다.
- **오래된 notebook 데이터로 검사합니다.** 현재 input 계약 및 schema로 fixture를 구성합니다.
- **Null과 미지 값을 무시합니다.** 의도한 처리 방식을 정하고 test합니다.
- **Serving readiness 검사를 품질 근거로 봅니다.** Outcome은 별도 metric으로 평가합니다.
- **배포 후보와 다른 artifact를 test합니다.** 등록 version과 dependency를 사용합니다.
- **오류 뒤 placeholder output을 반환합니다.** 필수 input 또는 dependency가 없으면 명확히 실패합니다.
:::

:::exam-lens 시험 초점
- Unit, integration, end-to-end, deployment validation의 차이를 구별합니다.
- Schema, key, timestamp, model output에 대한 assertion을 고릅니다.
- Happy path뿐 아니라 잘못된 input과 실패 처리를 시험합니다.
- Release test에서 저장된 정확한 model artifact를 사용합니다.
- Test 통과 뒤에도 production monitoring이 필요한 이유를 설명합니다.
:::

## 요약
- 경계 test는 구성요소 사이의 데이터 계약을 확인합니다.
- 정상 입력과 실패 입력 모두 시험하고 incomplete batch를 성공으로 기록하지 않습니다.
- 각 test 계층은 서로 다른 위험을 검증하고 고유한 한계를 가집니다.
- 정확한 artifact, feature version, 환경, input snapshot을 test 근거에 연결합니다.
- Production monitoring은 실제 데이터 및 업무 outcome 변화에 대응하기 위해 계속 필요합니다.

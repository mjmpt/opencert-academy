---
id: dbmlp-l-2.2b
exam: databricks-machine-learning-professional
lang: ko
title: "Feature, model, serving interface 함께 시험"
summary: "Schema, feature lookup, model signature, prediction endpoint를 위한 계약 test와 staging integration 검사를 추가합니다."
---
## 시나리오
Health analytics 팀이 하나의 pull request에서 feature 변환과 custom model wrapper를 함께 변경했습니다. 변환 unit test는 통과했지만 staging endpoint가 model signature와 다른 열 이름 및 유형 때문에 요청을 거부합니다. Release engineer는 production traffic이 영향을 받기 전에 이런 계약 오류를 감지할 test를 추가해야 합니다.

## 알아야 할 내용
### Test를 경계에 맞추기
Unit test는 작고 분리된 함수를 검사합니다. 빠르고 null, 잘못된 범주, 빈 입력, threshold 계산 같은 경계 사례를 다룰 수 있습니다. 입력과 기대 출력을 명시하며 live production table, endpoint, 공유 mutable 환경에 의존해서는 안 됩니다. 변환이 결정적이면 작은 fixture만으로도 schema 또는 업무 규칙 회귀를 쉽게 발견할 수 있습니다.

Integration test는 구성요소가 함께 동작하는지 확인합니다. ML pipeline은 feature 계산, 학습, 모델 logging, inference, monitoring, serving을 연결할 수 있습니다. Feature 함수가 한 행에 맞는 값을 반환하는지 확인하는 unit test만으로는 등록 feature lookup이 entity key를 찾는지 또는 모델 endpoint가 요청 schema를 받는지 알 수 없습니다.

End-to-end test는 배포된 interface를 통해 workflow를 실행합니다. 임시 endpoint, catalog 권한, compute 시작, 대표 데이터가 필요할 수 있어 느리고 비용이 듭니다. Staging의 자산을 격리해 실행합니다. 이전 실패를 일으킨 integration 경계를 빠뜨리지 않는 범위에서 작은 dataset이나 적은 학습 반복으로 줄일 단계를 선택합니다.

### Test 데이터와 schema 계약
Schema test는 필수 열, 유형, 필요한 경우 null 허용, 안정적인 출력 이름을 확인해야 합니다. Feature pipeline은 값이 모두 맞아도 열 이름을 바꾸거나 `DOUBLE`을 `STRING`으로 바꾸면 downstream code를 깨뜨릴 수 있습니다. 유효 및 예상 오류를 나타내는 fixture를 사용합니다. Model 경로에 영향을 줄 수 있으면 중복 key, 누락값, 예상하지 못한 범주, timestamp 경계, 표본이 작은 그룹을 포함합니다.

작업이 순서를 보장하지 않는 한 정확한 행 순서를 기대하지 않습니다. 분산 변환은 순서를 유지하지 않을 수 있습니다. 대신 key로 레코드를 비교하거나 집계, 필요한 경우 정렬 결과, 또는 집합 동등성을 확인합니다. 부동소수점 결과에는 수치 연산으로 정당화되는 tolerance를 사용합니다. 취약한 완전 일치 검사는 피합니다.

Feature lookup에도 계약 검사가 필요합니다. Training set 또는 inference request에서 사용할 entity key와 시각을 입력으로 주고 선택된 feature 값을 알려진 원본 레코드와 대조합니다. 관측 시각 이후에 최신 source 값이 생기는 사례를 넣으면 미래 정보 누출 회귀를 찾을 수 있습니다. Online lookup은 기존 key와 누락 key를 모두 시험하고 문서화된 대체값 또는 실패 동작을 확인합니다.

### Endpoint 생성 전 모델 package 검증
Serving 환경은 training notebook과 다른 Python 환경일 수 있습니다. 깨끗한 환경에서 검증하면 package 누락, dependency 충돌, 모델 역직렬화 실패, 모델 입력과 맞지 않는 request payload를 찾습니다. Model signature는 모델이 기대하는 입력과 출력을 설명합니다. 요청에 필수 필드가 빠지거나 유형이 바뀌거나 형식이 다르면 로컬 notebook 예측이 성공해도 serving request는 실패할 수 있습니다.

기록된 signature 또는 input example로 sample request를 만듭니다. 정상 요청과 service에 중요한 경계값을 시험합니다. 예를 들어 최소값, 지원되는 null, 알 수 없는 범주가 있습니다. Request example은 synthetic 또는 승인된 데이터를 사용합니다. 문서화된 필요 및 접근 정책이 없다면 test artifact에 production 개인 정보를 넣지 않습니다.

Endpoint integration test는 HTTP 성공 여부만 확인하지 않고 response 구조와 예상 data type을 살핍니다. 요청이 성공해도 잘못된 model version 또는 output field를 쓰고 있을 수 있습니다. 시험한 endpoint 구성과 model version을 기록합니다. 이후 deployment에서 model version, compute, package 환경, 입력 schema가 바뀌면 관련 integration test를 다시 실행합니다.

### CI 실패를 조치 가능하게 만들기
Test를 빠른 unit check가 pull request마다 실행되고 그다음 staging resource로 integration check가 도는 구조로 둡니다. Unit test 실패는 변경을 막습니다. Integration 결과는 pull request 또는 release 기록에 첨부합니다. 임시 endpoint와 table은 실행 후 정리하되 log와 간결한 근거는 남깁니다. 외부 service를 사용할 수 없어 실패한 경우 code assertion 실패와 구별해 보고합니다.

Test는 반복 가능해야 합니다. 관련 library version을 고정하거나 기록하고, 지원되는 경우 seed를 고정하며, 임시 경로를 분리합니다. 공유 table을 쓰면 전용 test schema와 정리 정책을 사용합니다. Production 자산을 파괴하는 integration test는 하지 않습니다. 동시에 실행되는 test끼리 방해하지 않고 모호한 레코드가 남지 않는 경우에만 staging catalog를 공유합니다.

| Test 계층 | 예시 단언 | 일반적 비용 |
|---|---|---|
| Unit | 변환 함수의 예상 schema와 값 | 낮음 |
| Contract | Feature key, model signature, request field의 일치 | 낮음에서 중간 |
| Integration | Feature, training, inference, monitoring 연결 | 중간 |
| Endpoint | 임시 serving endpoint가 요청을 받고 예상 response 구조를 반환 | 중간에서 높음 |

## 실제 적용
Health 팀은 세 가지 검사를 추가합니다. 첫째, 정상값, null, 범위 밖 값으로 변경된 normalization 함수를 unit test합니다. 둘째, 변환된 DataFrame schema와 model signature를 대조하는 contract test를 실행합니다. 셋째, staging의 깨끗한 환경에서 모델을 load하고 synthetic request를 임시 endpoint에 보냅니다.

```python
def test_request_columns_match_signature(signature, request):
    expected = [field.name for field in signature.inputs]
    actual = list(request.keys())
    assert actual == expected

def test_normalization_handles_null():
    result = normalize_features(make_fixture(value=None))
    assert result.schema["normalized_value"].dataType.simpleString() == "double"
    assert result.count() == 1
```

Endpoint test는 model version, request schema, response 상태 및 field를 기록합니다. Prediction type과 행 수를 확인합니다. Model state와 runtime이 고정되지 않는 한 비결정 모델의 정확한 prediction을 요구하지 않습니다. 대신 시험한 artifact가 endpoint에서 제공되고 호환되는 response를 반환하는지 확인합니다.

## 흔한 실수
- **Unit test 통과를 end-to-end 보증으로 봅니다.** Feature 및 serving 경계에 integration 검사를 둡니다.
- **정상 경로만 시험합니다.** Null, schema 변경, 누락 key, 경계값을 포함합니다.
- **정렬되지 않은 분산 출력을 행 위치로 비교합니다.** 안정된 key 또는 정렬 결과로 대조합니다.
- **Training notebook 환경만 serving test에 사용합니다.** 깨끗한 model 환경에서 검증합니다.
- **실제 개인 정보를 request fixture로 보냅니다.** Synthetic 또는 승인된 test 데이터를 사용합니다.
- **운영 table이나 endpoint를 test에서 공유합니다.** 격리 staging resource와 정리 절차를 사용합니다.

## 시험 초점
- Unit, contract, integration, endpoint test를 구별합니다.
- Feature 및 inference 경계에 적합한 대표 fixture를 선택합니다.
- Schema, feature lookup key, model signature, response 구조를 검증합니다.
- 깨끗한 환경에서 package 및 serialization 문제를 찾습니다.
- Production resource를 노출하지 않는 staging test를 설계합니다.

## 요약
- Unit test는 분리 함수, integration test는 연결된 pipeline 구성요소를 검사합니다.
- Schema와 feature key를 명시적 계약으로 test합니다.
- Model signature와 package 환경은 serving 준비 상태의 일부입니다.
- Staging endpoint test에는 synthetic request와 시험한 버전을 사용합니다.
- Test 데이터를 격리하고 실패를 조치 가능하게 하며 임시 resource를 정리합니다.

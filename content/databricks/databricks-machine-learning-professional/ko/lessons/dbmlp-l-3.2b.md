---
id: dbmlp-l-3.2b
exam: databricks-machine-learning-professional
exam_version: Exam published September 30, 2025; guide updated September 30, 2025
objective_ids:
- dbmlp-3.2
lang: ko
title: 재현 가능한 dependency로 custom PyFunc 모델 패키징
summary: Custom model의 code, dependency, signature, artifact를 포함해 일관되게 검증하고 serving합니다.
origin: ai-draft
sources:
- url: https://docs.databricks.com/aws/en/machine-learning/model-serving/model-serving-quickstart
  title: Model Serving quickstart
  checked: '2026-12-19'
  expect:
  - MLflow
  - Unity Catalog
- url: https://docs.databricks.com/aws/en/machine-learning/model-serving/deploy-custom-python-code
  title: Package your model for Model Serving
  checked: '2026-12-19'
  expect:
  - PythonModel
  - load_context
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
물류 회사의 ranking model은 scikit-learn estimator와 직접 작성한 normalization 단계를 결합합니다. Estimator만으로는 notebook에서 잘 작동하지만 serving 팀은 notebook의 Python 환경을 재현하거나 필요한 vocabulary file을 찾지 못합니다. Model owner는 prediction code와 dependency를 MLflow로 패키징해 기록하고 Unity Catalog에 등록함으로써 배포 version의 출처를 추적할 수 있게 합니다.
:::

## 알아야 할 내용
### PyFunc가 prediction 계약을 정의
MLflow Python model flavor는 Python model 구현을 통해 custom inference 로직을 지원합니다. Model loading 로직은 context를 이용해 artifact 및 dependency 정보에 접근할 수 있습니다. Prediction method는 입력 데이터를 받아 지원되는 표현으로 예측을 반환합니다. Serving system은 내부 estimator가 무엇인지 알 필요 없이 이 interface로 model artifact를 load할 수 있습니다.

계약은 Python class 하나보다 넓습니다. 예상 요청 열과 유형, 출력 구조, preprocessing 동작, artifact, inference에 필요한 library를 포함합니다. Signature는 입력 및 출력 schema를 설명하고 input example은 예상 모양을 문서화해 logging 검증에 도움을 줍니다. 이 둘도 실제 serving interface에 대한 integration test를 대신하지 않습니다.

Model 동작을 정의하는 변환은 패키지된 inference 경로 또는 별도 버전 관리 feature 계약에 포함합니다. Notebook에서 one-hot encoding, normalization, vocabulary lookup을 한 뒤 estimator를 호출했다면 그 code를 빼면 모델 동작이 바뀝니다. 재현 가능한 artifact는 학습 때 사용한 변환을 보존하거나 serving 설계의 일부로 명시된 관리 feature service를 호출해야 합니다.

### Dependency와 artifact를 명시
Package에는 model load와 실행에 필요한 library를 선언합니다. 재현성에 중요하면 호환 dependency version을 고정합니다. Interactive cluster에만 설치된 library를 선언 없이 사용하는 model은 개발 중에는 되지만 깨끗한 serving 환경에서 실패할 수 있습니다. Clean-environment load는 숨겨진 dependency를 찾는 데 유용합니다.

Artifact는 label mapping, tokenizer vocabulary, calibration data처럼 Python code 외에 모델이 필요로 하는 입력입니다. 바뀌거나 사라질 수 있는 workspace 경로에 의존하지 말고 model과 함께 기록합니다. Custom Python model에서는 context로 logging된 artifact를 읽을 수 있습니다. Secret을 모델 artifact에 넣지 않습니다. Credential은 runtime에 적절한 secret 또는 identity mechanism으로 제공합니다.

Unity Catalog 등록은 관리되는 model identity와 version 이력을 제공합니다. 배포 모델을 artifact 및 접근 경계와 연결하는 데 도움이 됩니다. 등록 자체가 모델이 안전하거나 정확하거나 production 요청과 호환됨을 증명하지는 않습니다. Evaluation, approval, deployment control은 별도의 책임입니다.

### Load, serialization, serving 동작 test
Training notebook이 살아 있을 때만 동작하는 것이 아니라 log와 load를 거친 model이 실행되어야 합니다. 저장 artifact를 깨끗한 process에서 시험합니다. Loader가 모델을 재구성하고 artifact를 찾고 기대한 행 수와 output column으로 prediction을 반환하는지 확인합니다. 해당 input이 유효하면 null, 경계값, 대표 category도 시험합니다.

Python 또는 dependency version이 바뀌면 serialization에 영향을 줄 수 있습니다. 지원되는 serialization 방식을 사용하고 기록된 runtime 환경을 보존합니다. Custom model이 Python 외부 runtime 또는 외부 service를 감싸면 그 dependency를 식별하고 network 접근, identity, timeout, failure handling을 따로 검증합니다. Package된 model은 이용 불가능한 외부 dependency를 안정적으로 만들어주지 않습니다.

| Package 구성요소 | 목적 | 검증 질문 |
|---|---|---|
| Python model code | Loading 및 prediction 구현 | 학습 preprocessing과 output을 재현하는가 |
| Dependency 명세 | Runtime library 선언 | 호환 version이 clean environment에 설치되는가 |
| Logging된 artifact | 보조 inference 데이터 제공 | 참조 file이 포함되고 version 관리되는가 |
| Signature 및 example | 요청과 응답 구조 설명 | 실제 client payload가 계약을 만족하는가 |
| Unity Catalog model version | 관리 identity와 lineage 제공 | Deployment identity가 승인 version을 읽는가 |

## 실제 적용
Model author는 estimator와 vocabulary를 logging된 artifact에서 읽는 wrapper를 작성합니다. Wrapper는 필요한 열을 확인하고 안정된 이름의 prediction 열을 반환합니다. Logging 때 input example, signature, dependency 환경을 기록합니다. 정확한 API는 workspace에서 지원하는 MLflow version에 따라 달라지므로 project는 그 version을 기록하고 알맞은 API reference를 사용합니다.

```python
import mlflow
import pandas as pd
from mlflow.pyfunc import PythonModel

class RiskModel(PythonModel):
    def load_context(self, context):
        self.vocabulary = pd.read_parquet(context.artifacts["vocabulary"])

    def predict(self, context, model_input, params=None):
        required = {"income", "region"}
        missing = required.difference(model_input.columns)
        if missing:
            raise ValueError(f"Missing input columns: {sorted(missing)}")
        # Apply the same versioned preprocessing and estimator logic used in training.
        return pd.DataFrame({"risk_score": score_rows(model_input, self.vocabulary)})
```

등록 전에는 in-memory training object만이 아니라 logging된 model을 대표 입력으로 시험합니다. 알려진 fixture와 prediction을 비교하고 output 행이 input과 정렬되는지 검사합니다. Fixture는 private training data 복사본이 아니라 기대 동작을 표현합니다. 그 후 통제된 write permission을 사용해 의도한 Unity Catalog catalog 및 schema에 검증 artifact를 등록합니다.

Release pipeline은 등록 model 이름과 version을 기록합니다. 별도 deployment identity에 승인 version을 읽을 권한을 주고 target serving endpoint에 배포합니다. 문서화된 endpoint 입력 형식으로 요청을 보내 응답 schema를 확인합니다. 필수 열이 누락된 경우 오해를 일으키는 score 대신 통제된 오류가 나오는지도 검증합니다.

:::predict 패키지에는 올바른 라이브러리 버전이 명시됐습니다. 작성자 컴퓨터에서는 로드되지만 깨끗한 워커에서는 어휘 파일이 없어 실패합니다. 별도로 무엇을 포함해야 할까요?
어휘 파일을 모델 아티팩트로 포함하고 로드한 모델 컨텍스트를 통해 접근합니다. 의존성 목록은 설치할 소프트웨어를 설명할 뿐 학습 시 결정된 정확한 토큰 순서를 복원할 수 없습니다. 이 버전에 속한 어휘를 기록하고 작성자의 홈 디렉터리가 없는 환경에서 패키지를 로드합니다. 알려진 문구를 점수화하고 결과를 기록된 값과 비교합니다. 이름은 같지만 토큰 순서가 다른 파일은 단순 존재 검사를 통과하면서 모든 특성 인덱스를 바꿀 수 있습니다.
:::

:::warning 흔한 실수
- **Estimator만 패키징합니다.** Prediction에 영향을 주는 preprocessing 및 보조 파일을 포함합니다.
- **Cluster에 설치된 library를 가정합니다.** Dependency 환경을 선언하고 시험합니다.
- **Workspace 경로를 model artifact로 사용합니다.** 필요한 파일을 기록하거나 관리 service를 사용합니다.
- **Signature가 정확성을 보장한다고 생각합니다.** 의미적 동작 및 대표 payload도 시험합니다.
- **Unity Catalog 등록을 model 승인으로 봅니다.** Evaluation 및 release gate를 별도로 적용합니다.
- **Training notebook에서만 시험합니다.** 배포 전에 저장 artifact를 clean process에서 load합니다.
:::

:::exam-lens 시험 초점
- Custom PyFunc에 필요한 code, dependency, artifact, signature를 식별합니다.
- Training-time preprocessing이 inference에 제공되어야 하는 이유를 설명합니다.
- Model registration 및 governance와 평가를 구별합니다.
- Clean environment 및 실제 serving 계약으로 logging artifact를 검증합니다.
- Runtime 권한을 model package 파일과 분리합니다.
:::

## 요약
- Custom PyFunc는 MLflow 공통 interface 뒤에 custom inference 동작을 둡니다.
- 전처리와 보조 파일을 포함해 dependency 및 artifact를 명시적으로 관리합니다.
- Signature와 input example로 요청 및 응답 계약을 드러냅니다.
- Unity Catalog는 model identity와 version을 관리하지만 품질을 승인하지 않습니다.
- 저장 artifact를 깨끗한 환경 및 serving 요청에서 시험한 뒤 배포합니다.

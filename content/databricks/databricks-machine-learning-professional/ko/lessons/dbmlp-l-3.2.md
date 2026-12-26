---
id: dbmlp-l-3.2
exam: databricks-machine-learning-professional
exam_version: Exam published September 30, 2025; guide updated September 30, 2025
objective_ids:
- dbmlp-3.2
lang: ko
title: 사용자 정의 PyFunc 모델 패키징 및 조회
summary: 사용자 정의 추론 로직과 아티팩트를 MLflow PyFunc로 묶고 Unity Catalog에 등록해 서빙 endpoint를 호출합니다.
origin: ai-draft
sources:
- url: https://docs.databricks.com/aws/en/machine-learning/model-serving/deploy-custom-python-code
  title: Package your model for Model Serving
  checked: '2026-12-19'
  expect:
  - custom Python model
  - load_context
  - Unity Catalog
- url: https://docs.databricks.com/aws/en/machine-learning/model-serving/glossary
  title: Model Serving overview
  checked: '2026-12-19'
  expect:
  - REST API endpoints
  - MLflow Deployments SDK
- url: https://docs.databricks.com/aws/en/machine-learning/feature-store/feature-function-serving
  title: Feature Serving endpoints
  checked: '2026-12-19'
  expect:
  - predict() API
  - machine-to-machine OAuth tokens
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
사기 탐지팀은 전처리가 포함되지 않는 프레임워크의 분류기를 사용합니다. 각 요청에서 로그 변환을 적용하고 보정 아티팩트를 불러와 확률과 검토 레이블을 반환해야 합니다. 엔지니어는 추론에 필요한 코드와 파일을 보존하고 Unity Catalog에 등록하며 지원되는 서빙 인터페이스로 조회할 수 있는 모델 객체가 필요합니다.
:::

## 알아야 할 내용
### 사용자 동작이 필요하면 custom PyFunc 선택
MLflow `pyfunc` flavor는 공통 예측 인터페이스입니다. 사용자 정의 PyFunc는 MLflow 기본 flavor가 없는 프레임워크를 감싸거나 전처리·후처리, 요청별 로직을 구현할 수 있습니다. 기존 native flavor가 적절하고 사용자 로직이 필요 없다면 우선 native flavor를 사용합니다. wrapper는 직접 유지할 코드와 종속성을 추가합니다.

사용자 모델은 `predict`를 구현합니다.

이 메서드에서 요청 열과 타입을 검사하고 변환, 추론, 결과 형식화를 합니다.

가중치나 lookup 파일을 불러와야 하면 모델 초기화 때 한 번 실행되는 `load_context`로 적재합니다.

매 요청마다 같은 파일을 읽으면 불필요한 지연과 I/O가 발생합니다.

필요한 가중치, tokenizer, 보정 파일은 모델 아티팩트로 패키징합니다.

개발자 노트북 파일시스템이나 기록되지 않은 mutable 원격 파일에 의존하지 않습니다.

### Unity Catalog 등록 및 거버넌스
Unity Catalog에 모델을 등록하면 관리되는 모델 정체성과 버전이 만들어집니다. 이름은 catalog, schema, model name으로 구성합니다. 등록은 workspace 간 접근 제어, lineage, 검색을 지원합니다. 등록 identity에 필요한 catalog, schema, 모델 생성 권한을 부여합니다. endpoint 조회 권한이 있다고 해서 모델 레지스트리 쓰기 권한까지 필요한 것은 아닙니다.

로그한 모델에는 적절한 입력 예제와 signature를 포함합니다. Signature는 입력·출력 구조를 명시해 호환되지 않는 요청을 찾는 데 도움이 됩니다. endpoint를 만들기 전 모델이 로드되어 예측하는지 검사합니다. 학습 노트북의 import가 성공해도 서빙 환경에 패키지, 아티팩트, Python 버전이 없으면 실패할 수 있습니다.

### 지원 인터페이스로 배포 및 조회
Model Serving은 등록 모델 버전을 endpoint 뒤에서 제공합니다. Serving UI, Databricks CLI, REST API, MLflow Deployments SDK로 관리할 수 있습니다. 준비된 endpoint에는 문서화된 JSON 요청을 보내 예측을 받습니다. 요청은 signature와 인터페이스를 따라야 합니다. 다운스트림 연결 전 대표값, 누락 필드, 출력 형태를 시험합니다.

MLflow Deployments SDK는 Python endpoint client를 제공합니다.

문서의 Feature Serving 예시에서 `predict` API는 experimental로 표시되므로 변경 가능성을 고려합니다.

이미 HTTP 통합을 사용하는 경우 REST 요청도 선택할 수 있습니다.

개발 시 UI에서 endpoint를 조회하고 요청 예시를 얻을 수도 있습니다.

프로덕션 자동화 인증에는 승인된 방식을 사용하고 Databricks는 machine-to-machine OAuth token을 권장합니다.

토큰을 query string, notebook, 입력, Git 설정에 넣지 않습니다.

### 요청과 응답 설계
`predict`는 각 요청을 신뢰할 수 없는 입력으로 처리합니다. 필수 열과 타입을 검증하고 문서화된 선택값만 허용하며 예측 가능한 구조를 반환합니다. 내부 traceback이나 파일 경로를 호출자에게 노출하지 않습니다. 문제 해결에 필요한 운영 맥락만 기록하고 민감 페이로드는 불필요하게 보관하지 않습니다.

출력은 소비자 계약과 맞아야 합니다.

위험 점수 API는 확률과 결정 레이블을 반환할 수 있습니다.

배치 작업은 입력 행마다 출력 행 하나를 요구할 수 있습니다.

여러 출력을 반환하면 순서나 키를 정의합니다.

| 구성요소 | 책임 | 검증 |
|---|---|---|
| `predict` | 입력 확인, 변환, 추론, 출력 형식화 | 알려진 입력의 필드·타입 확인 |
| `load_context` | 초기화 때 패키지 아티팩트 적재 | 서빙 환경에 필요한 파일 존재 |
| MLflow signature | 입력·출력 스키마 설명 | 요청이 signature와 일치 |
| Unity Catalog 모델 | 모델 버전과 접근 관리 | catalog, schema, 권한, lineage |
| Model Serving endpoint | 버전을 추론 인터페이스로 제공 | 준비 상태와 응답 요구 확인 |
| Client 또는 REST | 요청과 응답 처리 | 인증, 페이로드, 오류 처리 |

## 실제 적용
사기 분류기 wrapper는 패키지된 분류기를 적재해 열을 변환하고 확률을 반환합니다. PyFunc로 기록하고 Unity Catalog 모델 이름에 등록합니다. 입력 예제로 요청 구조를 선언한 뒤 버전을 불러 예측합니다.

```python
import mlflow
import numpy as np
import pandas as pd


class FraudScorer(mlflow.pyfunc.PythonModel):
    def load_context(self, context):
        import joblib
        self.classifier = joblib.load(context.artifacts["classifier"])

    def predict(self, context, model_input):
        required = {"amount", "miles_from_home"}
        missing = required.difference(model_input.columns)
        if missing:
            raise ValueError(f"Missing required input columns: {sorted(missing)}")
        features = np.log1p(model_input[["amount", "miles_from_home"]])
        score = self.classifier.predict_proba(features)[:, 1]
        return pd.DataFrame({"fraud_score": score})
```

기록 시 모델 객체, 분류기 아티팩트, 입력 예제, 종속성, Unity Catalog 등록 이름을 지정합니다. 대상 Databricks Runtime의 MLflow API를 확인하고 등록 버전을 검증합니다. 해당 버전으로 endpoint를 만들고 준비 상태까지 기다립니다.

```python
import mlflow.deployments

client = mlflow.deployments.get_deploy_client("databricks")
response = client.predict(
    endpoint="fraud-scoring",
    inputs={
        "dataframe_records": [
            {"amount": 125.0, "miles_from_home": 3.4}
        ]
    },
)
```

애플리케이션은 구성된 workspace 자격 증명과 승인된 OAuth 설정으로 client를 생성합니다. timeout과 서비스 오류를 처리하고 비밀이나 불필요한 고객 데이터를 기록하지 않습니다. 상관관계 ID는 기록할 수 있으며 응답은 계약에 맞는지 검사합니다.

:::predict 사용자 지정 모델은 노트북에서 확률을 반환하고 패키지 예측 메서드에서는 클래스 이름을 반환합니다. 통합 테스트는 어떤 출력을 검사해야 할까요?
PyFunc 인터페이스로 패키지 모델을 로드하고 대표 입력으로 예측 메서드를 호출합니다. 반환된 이름, 형태, 자료형을 클라이언트 계약과 비교합니다. 노트북 확률은 다른 경로를 시험합니다.
:::

:::warning 흔한 실수
- 단순 모델에도 필요 없는 custom wrapper를 만듭니다. 적절한 native flavor를 우선 고려합니다.
- 매 요청마다 아티팩트를 읽습니다. 초기화에서 한 번 로드합니다.
- 학습 환경의 패키지가 서빙에도 있다고 가정합니다. 배포 환경에서 종속성을 검사합니다.
- 입력 예제와 signature를 생략합니다. 계약을 명시하고 대표 요청을 시험합니다.
- 토큰이나 고객 정보를 payload와 로그에 둡니다. 안전한 인증과 최소 데이터 원칙을 적용합니다.
- endpoint 준비 전에 호출을 통합합니다. 상태를 확인한 후 요청을 시험합니다.
:::

:::exam-lens 시험 초점
- native flavor와 custom PyFunc의 선택 기준을 설명합니다.
- `predict`와 `load_context`의 생명주기 역할을 구분합니다.
- 아티팩트 패키징, signature, Unity Catalog 등록의 역할을 설명합니다.
- 지원되는 endpoint 호출과 인증을 설계합니다.
- 입력 검증, 출력 계약, 오류 처리를 적용합니다.
:::

## 요약
- PyFunc는 추론 로직과 필요한 아티팩트를 하나의 모델 인터페이스로 제공합니다.
- 초기화 파일은 `load_context`에서 한 번 적재합니다.
- Unity Catalog는 모델 버전, 권한, lineage를 관리합니다.
- Serving 요청은 signature와 출력 계약을 따라야 합니다.
- 인증정보와 민감 입력을 보호하고 호출 오류를 처리합니다.

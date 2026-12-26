---
id: ghc-l-5.1b
exam: github-copilot
exam_version: skills measured as of August 7, 2026
objective_ids:
- ghc-5.1
lang: ko
title: 샘플 데이터 생성 및 레거시 코드 현대화
summary: GitHub Copilot과 테스트 가드레일을 사용하여 합성 샘플 데이터셋을 안전하게 생성하고 레거시 코드베이스를 점진적으로 현대화하거나 번역합니다.
origin: ai-draft
sources:
- url: https://docs.github.com/en/copilot/tutorials/automate-workflows/modernize-legacy-code
  title: Rewrite a large app in a new language with AI (GitHub Docs)
  checked: 2026-12-18
  expect:
  - rewrite_plan.md
  - translate first, redesign later
  - github actions tests
- url: https://docs.github.com/en/copilot/tutorials/copilot-cookbook/refactor-code/translate-code
  title: Translating code to a different programming language (GitHub Docs)
  checked: 2026-12-18
  expect:
  - translate code
  - perl
  - typescript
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
한 리테일 플랫폼 팀은 유지보수 부담이 큰 두 가지 자산을 운영하고 있습니다. 재고 텍스트 파일을 검증하는 15년 된 Perl CLI 유틸리티와, 매주 진행되는 기능 릴리스를 중단하지 않으면서 TypeScript로 점진적 마이그레이션을 해야 하는 레거시 Python 2/Flask 모놀리스입니다. 동시에 QA 팀은 프로덕션 고객 데이터를 전혀 건드리지 않고도 다국어 주소, 엣지 케이스 날짜, 경계 주문 금액을 포괄하는 현실적인 JSON 및 SQL 시드 데이터셋이 필요합니다. 여러분은 GitHub Copilot으로 샘플 데이터를 생성하고 레거시 시스템을 현대화하는 안전한 워크플로를 구축해야 합니다.
:::

## 알아야 할 핵심 내용

### 현실적인 샘플 데이터를 안전하게 생성하기

개발자와 테스터는 JSON 페이로드, CSV 픽스처 또는 데이터베이스 시드 스크립트를 수작업으로 작성하느라 많은 시간을 소비하곤 합니다. 명확한 스키마와 경계 요구사항을 제공하면 GitHub Copilot은 구조화된 합성 데이터를 매우 잘 생성합니다.

- **프라이버시 우선 합성 데이터 생성**: 테스트 픽스처를 만들기 위해 실제 고객 PII, 프로덕션 덤프, 기밀 금융 기록을 프롬프트에 절대 붙여 넣지 마십시오. 대신 **스키마**(TypeScript 인터페이스, SQL `CREATE TABLE`, JSON Schema 또는 OpenAPI 정의)만 제공하고 Copilot에 가상 레코드를 합성하도록 요청합니다.
- **픽스처에 경계 사례 포함하기**: 빈 선택적 필드, 멀티바이트 UTF-8 문자, 윤일(leap-day) 타임스탬프, 0 또는 최대 정수 한계, 부정 테스트용 잘못된 형식의 행처럼 까다로운 형태를 명시적으로 요청합니다.
- **형식 간 일관성 유지**: Copilot은 동일한 엔터티 정의로부터 서로 일치하는 SQL `INSERT` 시드, JSON 모의 응답, CSV 테스트 파일을 한 번에 생성할 수 있습니다.

### 독립형 레거시 코드 번역하기

이전 언어를 유지보수할 수 있는 엔지니어가 거의 없어 레거시 Perl이나 Bash 스크립트를 Python이나 TypeScript로 마이그레이션하는 것과 같은 독립형 유틸리티의 경우, 명확한 동등성(parity) 요구사항을 제공하면 Copilot이 문법과 의미를 빠르게 번역합니다.

1. **정확한 동작 및 오류 의미론 보존**: 입력, 종료 코드(exit code), 오류 메시지, 엣지 케이스 처리(예: 바이너리 파일 탐지 또는 경로 검증)가 동일하게 유지되어야 함을 Copilot에 명시적으로 지시합니다.
2. **대상 언어의 관용구와 타이핑 채택**: 대상 언어의 안전성을 무시하는 줄 단위 직역 대신 엄격한 타입(TypeScript 인터페이스, Python 타입 힌트)과 표준 라이브러리 동등 기능을 요청합니다.
3. **나란히 실행하는 테스트로 동등성 검증**: 동일한 정상 픽스처와 비정상 픽스처에 대해 레거시 스크립트와 번역된 스크립트를 모두 실행하고 stdout, stderr, 종료 코드를 비교(diff)합니다.

### 대규모 레거시 애플리케이션을 점진적으로 현대화하기

대규모 프로덕션 코드베이스를 한 번에 다시 작성하는 방식("빅뱅 재작성")은 거의 항상 중단되거나 배포 중인 기능을 망가뜨립니다. GitHub가 문서화한 현대화 워크플로는 **점진적이고 테스트로 게이트된(test-gated) 접근 방식**을 사용합니다.

- **먼저 번역하고 나중에 재설계하기(Translate first, redesign later)**: 언어 번역과 동작 재설계를 섞지 않도록 마이그레이션 중에는 외부 API, 동작, 알고리즘을 동일하게 유지합니다.
- **구조화된 계획 파일(`REWRITE_PLAN.md`) 사용**: 변환할 모듈, 대상 규칙, 명시적 규칙("할당된 부분만 다시 작성하고, 기존 구현은 새 코드를 호출하는 얇은 래퍼(thin wrapper)로 대체한다")을 추적합니다.
- **자동화된 CI 및 브랜치 규칙 세트 적용**: GitHub Actions의 기존 엔드투엔드 및 통합 테스트를 모든 풀 리퀘스트마다 실행하고, 브랜치 보호 규칙 세트로 테스트가 통과하고 인간 엔지니어가 diff를 검토하기 전까지 병합을 차단합니다.
- **지원 중단된 프레임워크 및 버전 처리**: 프레임워크 버전을 업그레이드할 때(예: Java 8에서 Java 21로, 또는 .NET Framework에서 최신 .NET으로)는 IDE/에이전트 워크플로에 `.github/copilot-instructions.md`의 명시적인 대상 버전 제약 조건을 결합합니다.

| 작업 | 범위 | 핵심 Copilot 전략 | 필수 안전장치 |
| --- | --- | --- | --- |
| 샘플 데이터 생성 | 픽스처, SQL 시드, 모의 API | 스키마 + 경계 기준(`null`, UTF-8, 최댓값) 제공 | 프로덕션 PII 절대 제공 금지, 스키마 기반 검증 |
| 단일 파일 코드 번역 | 레거시 Perl, Bash, Python 2 스크립트 | 정확한 동작 동등성 + 관용적 대상 타입 요구 | 나란히 실행하는 골든 테스트 비교(stdout/종료 코드) |
| 대규모 앱 현대화 | 다중 모듈 모놀리스 마이그레이션 | `REWRITE_PLAN.md` + 얇은 래퍼를 통한 점진적 전환 | 엔드투엔드 CI 테스트 스위트 + 브랜치 규칙 세트 + 인간 리뷰 |

## 실무 작동 방식

먼저 실제 고객 레코드를 노출하지 않고 스키마로부터 안전한 합성 샘플 데이터를 생성합니다.

```text
Using the schema in #file:db/schema/orders.sql, generate 8 SQL INSERT statements and matching JSON API test fixtures.
Include:
- 2 normal multi-line-item orders in USD and EUR.
- 2 orders with null optional discount codes and UTF-8 customer names (no real names; use fictional placeholders).
- 2 boundary orders: one with total_cents = 0 and one at maximum integer price.
- 2 malformed JSON payloads (negative quantity, invalid ISO currency) for negative validation tests.
```

두 번째로, 동등성 검사를 엄격하게 유지하면서 레거시 스크립트를 번역합니다.

```text
Convert #file:scripts/legacy_count.pl from Perl to TypeScript (Node.js 22 with strict types).
Requirements:
- Preserve exact path-validation checks, binary-file rejection, and stdout/error messages.
- Use Node `fs/promises` and `path` modules instead of external npm packages.
- Write a verification shell script that runs both the Perl script and compiled TypeScript version on 4 test files (missing, binary, empty, multi-line) and compares outputs.
```

세 번째로, 다중 모듈 레거시 재작성의 경우 Copilot 에이전트나 개발자가 풀 리퀘스트당 하나의 작은 모듈을 변환할 수 있도록 리포지토리 루트에 `REWRITE_PLAN.md`를 커밋합니다.

```markdown
# Rewrite plan: Python to TypeScript

## Rules
- Translate first, redesign later: preserve API payloads, status codes, and edge-case rounding.
- Rewrite one module per PR; keep a thin compatibility wrapper until callers migrate.
- Do not mix unrelated bug fixes or schema changes into translation PRs.
- Every PR must pass `npm test` and existing end-to-end integration checks before human review.
```

마이그레이션된 각 조각을 얇은 래퍼 뒤에 격리하고 모든 PR에서 기존 통합 테스트를 실행함으로써, 팀은 레거시 코드를 안전하게 줄여 나가면서도 새로운 기능을 중단 없이 계속 배포할 수 있습니다.

### 진단 예시: 생성된 테스트 데이터를 스키마에 맞게 유지하기

생성된 샘플 데이터는 의도한 인터페이스를 테스트할 때만 유용하다. 예시 요청에는 데이터 형태, 통화 기대값, 주문 범주, 유효하지 않은 사례가 정의되어 있다. 음수 수량이 일반 주문으로 사용되지 않도록 유효한 레코드와 의도적으로 잘못된 레코드를 구분한다. 유효한 USD 주문, 유효한 EUR 주문, 누락된 선택 필드, 잘못된 통화 문자열 등 각 fixture의 목적을 분명히 한다. 어떤 레코드가 수락되고 어떤 레코드가 유효성 검사 오류를 내야 하는지 어서션으로 확인한다.

레거시 코드를 변환할 때는 재작성을 요청하기 전에 작은 합성 기준 데이터 세트를 만든다. 일반 입력, 빈 입력, 존재하지 않는 경로, 기존 유틸리티가 파일을 다룬다면 바이너리 파일 사례를 포함한다. 새 프로그램의 컴파일 여부만 보지 말고 종료 상태, 표준 출력, 표준 오류, 결과 데이터를 비교한다. 호출자가 의존하는 경로 검사와 순서를 보존한다. 출력 형식이나 오류 동작을 바꿔야 한다면 그 변경을 문서화하고 예상 fixture를 의도적으로 갱신한다.

현대화는 작은 단계로 진행할 때 검토하기 쉽다. 먼저 현재 동작을 보존하는 변환을 요청한 다음 기준 데이터 세트를 실행한다. 동등성이 확인된 뒤에 별도의 정리 작업을 고려한다. 이렇게 하면 회귀의 원인을 구분하기 쉽다. fixture는 합성 데이터로 유지하고 고객 이름, 계정 식별자, 프로덕션 기록을 프롬프트에 복사하지 않는다.

:::predict 근거: 유효하다고 표시된 생성 fixture에 quantity -2가 들어 있지만 요청에서는 음수 수량을 잘못된 입력 테스트에만 사용한다. JSON 분석 여부만 확인하기 때문에 테스트는 통과한다. 검토자는 무엇을 해야 하는가?
분석과 스키마 유효성 검사를 혼동하지 않는다. 음수 수량을 명시적으로 유효하지 않은 fixture로 옮기고 예상되는 유효성 검사 결과를 어서션으로 확인하며 양수 수량의 실제 유효 레코드를 추가한다. fixture로 변환이나 구현을 평가하기 전에 필수 스키마 전체와 예상 결과를 확인한다.
:::

```oca-lab
{
  "id": "ghc-5-1b-legacy-parity",
  "type": "branch",
  "title": "변환 중 레거시 동작 보존하기",
  "prompt": "합성 마이그레이션 근거: 레거시 유틸리티는 행을 입력 순서대로 반환하고, 파일이 없으면 표준 오류에 메시지를 출력하며 0이 아닌 종료 상태를 반환하고, 바이너리 입력은 건너뛴다. 변환된 프로그램은 컴파일되지만 테스트는 일반 텍스트 파일 하나만 확인한다. 다음 검토 단계와 동등성 근거를 선택한다.",
  "trademark": "합성 팀 근거를 사용한 GitHub Copilot 워크플로 예시 연습.",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "변환은 컴파일되지만 일반 파일 테스트가 하나뿐이다. 현대화 전에 무엇을 해야 하는가?",
      "choices": [
        {
          "label": "컴파일되었으므로 동작도 동등하다고 보고 승인한다.",
          "verdict": "avoid",
          "outcome": "컴파일만으로는 관찰 가능한 출력이나 실패 사례를 비교할 수 없다.",
          "explain": "컴파일 여부만이 아니라 동등성 근거를 사용한다."
        },
        {
          "label": "기존 동작을 기록하기 전에 인터페이스와 오류 메시지를 다시 작성한다.",
          "verdict": "avoid",
          "outcome": "계약을 먼저 바꾸면 변환이 동작을 보존했는지 판단하기 어려워진다.",
          "explain": "변환과 의도적인 변경을 분리한다."
        },
        {
          "label": "일반, 빈 입력, 경로 없음, 바이너리 사례를 포함한 합성 기준 데이터 세트를 만든다.",
          "verdict": "best",
          "outcome": "이 세트는 정리 작업 전에 명시된 동작을 검증한다.",
          "explain": "각 사례의 예상 동작을 먼저 정의한다.",
          "next": "second"
        }
      ]
    },
    "second": {
      "prompt": "기준 데이터 세트가 준비되었다. 어떤 비교가 의미 있는 동등성 근거를 제공하는가?",
      "choices": [
        {
          "label": "일반 파일에서 성공적으로 종료되는지만 비교한다.",
          "verdict": "avoid",
          "outcome": "그러면 출력 순서, 오류, 파일 없음과 바이너리 사례를 놓친다.",
          "explain": "정상 경로만으로는 동등성을 입증할 수 없다."
        },
        {
          "label": "소스 코드 길이와 변수 이름을 비교한다.",
          "verdict": "avoid",
          "outcome": "텍스트가 비슷하다고 동작까지 같다는 뜻은 아니다.",
          "explain": "코드 모양이 아니라 결과를 비교한다."
        },
        {
          "label": "각 사례의 종료 상태, stdout, stderr, 결과 데이터를 비교한다.",
          "verdict": "best",
          "outcome": "이 비교는 합성 근거에 명시된 관찰 가능한 동작을 다룬다.",
          "explain": "두 버전에 동일한 fixture를 사용한다."
        }
      ]
    }
  }
}
```

:::warning 흔한 실수
- **실제 프로덕션 행을 붙여 넣으며 "이와 같은 샘플 데이터를 더 만들어 줘"라고 요청하기**: 프로덕션 PII나 금융 로그를 채팅에 복사하면 프라이버시 및 규정 준수 위험이 발생하므로 스키마와 합성 제약 조건으로만 프롬프트를 작성해야 합니다.
- **단일 프롬프트나 PR에서 빅뱅 재작성 시도하기**: 거대한 재작성은 아키텍처 변경과 번역 버그가 뒤섞여 사람이 안전하게 리뷰할 수 없게 됩니다.
- **번역과 재설계 혼합하기**: 언어를 번역하는 도중에 비즈니스 로직이나 API 형태를 바꾸면 동등성 테스트가 깨지고 회귀 버그가 숨어듭니다.
- **레거시 번역 중 엣지 케이스 보안 검사 누락하기**: 레거시 스크립트에는 고유한 경로 순회(path-traversal) 방어나 바이너리 검사가 포함된 경우가 많으므로 모든 방어 가드가 번역 후에도 살아 있는지 확인해야 합니다.
- **엔드투엔드 테스트 없이 현대화하기**: 병합을 게이트하는 자동화된 통합 테스트가 없으면 미묘한 동작 편차가 눈에 띄지 않은 채 프로덕션에 도달합니다.
:::

:::exam-lens 시험 핵심 포인트
- 실제 PII를 노출하지 않고 스키마와 경계 제약 조건을 사용하여 **합성 샘플 데이터**를 요청하는 방법을 숙지하십시오.
- **코드 번역** 모범 사례를 이해하십시오(정확한 기능, 오류 의미론, 보안 검사 보존 및 동등성 테스트로 검증).
- GitHub의 점진적 **레거시 현대화** 원칙을 기억하십시오: `REWRITE_PLAN.md`, **"먼저 번역하고 나중에 재설계하기"**, 얇은 래퍼를 동반한 작은 단위별 PR, 자동화된 CI 테스트 및 브랜치 규칙 세트.
:::

## 요약

- 순수 합성 값만을 사용해 스키마와 엣지 케이스 규칙으로부터 직접 테스트 픽스처, JSON 모의 객체, SQL 시드를 생성합니다.
- 엄격한 동작 동등성, 대상 언어 관용구, 나란히 실행하는 자동 검증을 명시하여 독립형 레거시 스크립트를 번역합니다.
- 대규모 레거시 코드베이스는 점진적으로 현대화합니다. 먼저 번역하고 얇은 래퍼 뒤에서 동작을 동일하게 유지하며 모든 PR을 자동화 테스트와 인간 리뷰로 게이트하십시오.

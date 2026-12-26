---
id: ghc-l-4.1
exam: github-copilot
exam_version: skills measured as of August 7, 2026
objective_ids:
- ghc-4.1
lang: ko
title: 프롬프트 구조, 컨텍스트 결정 방식 및 작성 모범 사례
summary: Copilot 프롬프트를 효과적으로 구조화하고, 에디터와 워크스페이스가 컨텍스트를 자동으로 결정하는 방식을 이해하며, 프롬프트 작성 모범 사례를 적용합니다.
origin: ai-draft
sources:
- url: https://docs.github.com/en/copilot/concepts/prompting-and-context/prompt-engineering
  title: Prompt engineering for GitHub Copilot (GitHub Docs)
  checked: 2026-12-18
  expect:
  - start general, then get specific
  - break complex tasks into simpler tasks
  - context
- url: https://docs.github.com/en/copilot/concepts/prompting-and-context/repository-indexing
  title: Repository indexing for GitHub Copilot (GitHub Docs)
  checked: 2026-12-18
  expect:
  - index
  - copilot
  - context
- url: https://docs.github.com/en/copilot/get-started/best-practices
  title: Best practices for using GitHub Copilot (GitHub Docs)
  checked: 2026-12-18
  expect:
  - be specific about your requirements
  - provide examples
  - coding practices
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
한 주니어 개발자가 에디터에 `README.md`만 열어 둔 채 Copilot Chat에 "fix my data importer"라고 질문합니다. 프로젝트가 실제로는 `encoding/csv`와 닫힌 두 파일에 정의된 사용자 지정 재시도 헬퍼를 사용하는 Go 마이크로서비스임에도, Copilot은 `pandas`를 사용한 일반적인 Python 스크립트로 응답합니다. 여러분은 Copilot이 컨텍스트를 자동으로 결정하는 방식, 넓은 의도에서 구체적 제약 조건으로 프롬프트를 구조화하는 방법, 그리고 첫 시도에 정확한 코드를 얻는 일상적인 프롬프트 작성 습관을 팀에 교육해야 합니다.
:::

## 알아야 할 핵심 내용

### GitHub Copilot이 컨텍스트를 결정하는 방식

프롬프트는 결코 고립된 상태로 평가되지 않습니다. Copilot은 사용자가 명시적으로 입력한 문장이나 주석을 환경에서 수집한 암묵적 **컨텍스트(context)**와 결합합니다.

- **IDE의 인라인 제안**: Copilot은 커서 **앞뒤 코드**(Fill-in-the-Middle), **현재 파일 이름과 확장자**, **열려 있는 인접 탭**(관련 심볼과 타입 일치), **프로젝트 구조 및 import**(콘텐츠 제외 대상 제외)를 검사합니다. 관련 인터페이스나 모델 파일을 인접 탭에 열어 두면 자동 완성 품질이 크게 향상됩니다.
- **IDE의 Copilot Chat**: 열린 파일과 활성 텍스트 선택 영역 외에도, Chat은 대화 기록, 워크스페이스/리포지토리 **인덱싱(indexing)**(프로젝트 전반의 시맨틱 코드 검색), 명시적 `#` 컨텍스트 변수(`#file`, `#selection`), 활성화된 사용자 지정 지침을 함께 반영합니다.
- **GitHub.com 및 Copilot CLI**: 활성 리포지토리, 풀 리퀘스트 diff, 이슈 본문, Copilot Space 소스, `@path` 파일 참조, 그리고 탐지된 `copilot-instructions.md` 또는 `AGENTS.md` 파일에서 컨텍스트를 가져옵니다.

### 효과적인 프롬프트의 해부학과 구조

GitHub는 인라인 주석, Chat, CLI, 에이전트 전반에 걸쳐 프롬프트를 구조화하는 명확한 패턴을 제시합니다.

1. **포괄적으로 시작해 구체화하기(Start general, then get specific)**: 무엇을 만들거나 해결할지 한 문장의 간결한 목표로 시작한 다음, 구체적인 요구사항(입력, 반환 타입, 오류 동작, 라이브러리, 성능 제한)을 나열합니다.
2. **핵심 요구사항을 시작과 끝에 배치하기**: LLM은 프롬프트의 시작 부분과 끝부분에 있는 지침에 더 큰 가중치를 두므로, 반드시 지켜야 할 제약 조건은 긴 문단 중간에 묻어 두지 말고 앞과 뒤에 배치합니다.
3. **복잡한 작업을 더 작은 단계로 나누기**: 거대한 단일 프롬프트로 다중 모듈 기능 전체를 요청하는 대신, 단일 책임 함수나 순차적 하위 작업으로 분해합니다.
4. **좋은 코딩 관행으로 의도 표현하기**: 의미 있는 함수 이름(`process` 대신 `parseInvoiceCsvRow`), 명확한 매개변수 타입, 최상위 독스트링(docstring)은 인라인 자동 완성을 위한 고신호 컨텍스트로 작용합니다.

### 프롬프트 작성 모범 사례

- **명시적인 입출력 예시 또는 단위 테스트 제공하기**: 예상 입력, 엣지 케이스, 반환 형태를 보여 주면 추상적인 설명보다 모호함이 훨씬 빠르게 해소됩니다.
- **정확한 파일과 심볼 참조하기**: 모델이 파일 이름이나 스키마를 추측하게 두지 말고 IDE Chat에서는 `#file:path/to/file`, Copilot CLI에서는 `@path`를 사용합니다.
- **원하는 라이브러리와 패턴을 긍정문으로 명시하기**: 기술 선택을 열어 두지 말고 "Go 표준 라이브러리 `encoding/csv`를 사용하고 `fmt.Errorf`로 오류를 감싸 반환할 것"처럼 구체적으로 지정합니다.
- **점진적으로 반복하기**: 한 번에 300줄을 재생성하기보다 작은 헬퍼를 생성하고 테스트로 검증한 뒤, 초점이 맞춰진 후속 프롬프트로 다듬어 나갑니다.

| 컨텍스트 신호 또는 관행 | 적용 대상 | Copilot에 전달되는 정보 | 개발자 조치 |
| --- | --- | --- | --- |
| 커서 앞뒤 코드(FIM) | 인라인 제안 | 직전의 문법, 타입, 예상 반환 흐름 | 커서 앞에 깔끔한 시그니처, 타입, 주석 작성 |
| 열려 있는 인접 탭 | 인라인 제안 및 Chat | 도메인 구조체, 인터페이스, 헬퍼 패턴 | 관련 `types`/`models` 탭을 열고 무관한 파일은 닫기 |
| 워크스페이스 / 리포지토리 인덱싱 | IDE Chat, 에이전트, GitHub.com | 파일 간 아키텍처와 기존 유틸리티 | 워크스페이스 인덱스 유지, 심볼 또는 `#file` 언급 |
| 일반 목표 -> 구체적 제약 조건 | Chat, CLI, 에이전트 프롬프트 | 먼저 범위 파악, 시작과 끝의 정확한 가드레일 | 목표로 시작하고 제약 조건을 불릿으로 정리, 허용 라이브러리 명시 |
| 작업 분해 | 인라인 및 Chat | 단계별 명확한 단일 책임 목표 | 다단계 워크플로를 순차적 함수로 분할 |

## 실무 작동 방식

주니어 개발자의 모호한 요청("fix my data importer")을 인라인 코딩과 Chat 모두에서 탄탄한 컨텍스트 설정과 구조화된 프롬프트로 다시 작성해 보십시오.

먼저 **인라인 자동 완성**을 위해 인접 탭에 `internal/importer/types.go`를 열어 Copilot이 정확한 `InvoiceRow` 구조체를 볼 수 있게 한 뒤, `internal/importer/csv.go` 안에 설명적인 시그니처와 주석을 작성합니다.

```go
package importer

import (
	"encoding/csv"
	"fmt"
	"io"
)

// ParseInvoices reads CSV rows from r using the header row (id,amount_cents,currency).
// It skips empty lines, rejects negative amounts, and returns all valid InvoiceRow records.
func ParseInvoices(r io.Reader) ([]InvoiceRow, error) {
```

`ParseInvoices`가 정확한 패키지(`encoding/csv`), 매개변수(`io.Reader`), 구조체(열린 탭의 `InvoiceRow`), 실패 규칙(빈 줄 건너뛰기, 음수 금액 거부)을 명시하고 있으므로, 인라인 고스트 텍스트가 즉시 Go 코드베이스와 일치하게 생성됩니다.

다음으로 **Copilot Chat**에서는 관련 파일을 명시적으로 첨부하고 일반적인 목표에서 구체적인 요구사항 순서로 프롬프트를 구성하십시오.

```text
Update #file:internal/importer/csv.go to support streaming large CSV files without loading the full file into memory.

Requirements:
- Use Go standard library `encoding/csv` and match error wrapping style in #file:internal/importer/errors.go.
- Process rows one at a time via a callback `func(InvoiceRow) error` and stop immediately on callback error.
- Reject negative `amount_cents` or non-3-letter `currency` codes with a descriptive row-numbered error.
- Do not add external third-party dependencies.
```

프롬프트가 상위 수준 목표로 시작해 `#file`로 정확한 파일을 고정하고, 제약 조건을 명확히 나열하며, 마지막에 중요한 의존성 경계를 다시 한 번 강조하고 있다는 점에 주목하십시오.

### 컨텍스트 요청을 검토 가능하게 만들기

프롬프트가 구체적이어도 모델이 프로젝트 계약을 정의하는 파일을 보지 못할 수 있습니다. 임포터 시나리오에서 `README.md`는 서비스를 설명할 수 있지만 닫힌 파일에 있는 헬퍼의 정확한 시그니처나 `InvoiceRow` 필드를 제공하지는 않습니다. IDE에서 해당 파일을 열거나 Chat에 명시적으로 첨부한 뒤 재사용해야 할 기존 동작을 지정하세요. 패키지 이름이나 광범위한 기능 설명만으로 비공개 인터페이스를 추론하도록 Copilot에 요청하지 마세요.

생성된 변경을 수락하기 전에 import 및 타입을 참조 파일과 대조하세요. 요청한 오류 동작이 저장소 규칙과 맞는지, 프롬프트에서 금지한 외부 종속성이 추가되지 않았는지 확인합니다. 잘 구성된 요청은 모호성을 줄이지만 결과에는 여전히 검토와 테스트가 필요합니다. 작업에 여러 관심사가 포함되면 단계별로 요청하세요. 데이터 계약 확인, 행 처리 구현, 오류 사례 추가, 테스트 작성 또는 실행 순서로 진행합니다. 이렇게 하면 이후 변경에서 유지되지 않은 요구사항을 더 쉽게 찾아낼 수 있습니다.

:::predict Copilot은 `pandas` 임포터를 `README.md`만 보고 제안했지만 저장소는 Go `encoding/csv`와 닫힌 파일에 정의된 재시도 헬퍼를 사용합니다. 두 불일치를 해결하려면 컨텍스트와 프롬프트 구조를 어떻게 바꿔야 합니까?

**답변:** 관련 Go 인터페이스와 재시도 헬퍼 파일을 열거나 명시적으로 첨부한 뒤 목표를 설명하고 입력, 오류, 종속성, 반환 값의 구체적인 제약을 나열합니다. 반드시 지켜야 하는 요구사항은 프롬프트의 시작과 끝에 두고 임포터 작업을 검토 가능한 단계로 나누세요.
:::

:::warning 흔한 실수
- **프롬프트 작성 전에 관련 인터페이스/스키마 탭을 닫기**: `types.go`나 `schema.prisma`가 닫힌 상태에서 인라인 자동 완성에 의존하면 Copilot이 기억으로 필드 이름을 추측하게 됩니다.
- **"make this better" 같은 모호한 한 줄 프롬프트 작성하기**: 목표 지표(지연 시간, 가독성, 오류 처리)나 언어 제약이 없으면 Copilot이 임의의 기본값을 선택합니다.
- **단일 프롬프트에 전체 하위 시스템 구현을 요청하기**: 거대한 프롬프트는 불완전하게 통합된 취약한 코드를 만들어 내며, 순차적 단계로 분해해야 테스트 가능한 깔끔한 단위가 나옵니다.
- **핵심 보안 또는 API 제약 조건을 긴 글 중간에 묻어 두기**: 반드시 지켜야 할 제약 조건은 프롬프트의 시작과 끝에 배치해야 합니다.
- **`handleData(x)` 같은 일반적이고 모호한 함수 이름 사용하기**: 빈약한 명명은 모델에서 의도 단서를 빼앗으며, 반대로 명확한 이름과 타입 애너테이션은 자동으로 자동 완성을 올바르게 유도합니다.
:::

:::exam-lens 시험 핵심 포인트
- Copilot이 표면별로 컨텍스트를 결정하는 방식을 파악하십시오(FIM을 통한 커서 앞뒤 코드, 파일명/확장자, 열려 있는 인접 탭, 프로젝트 구조, 워크스페이스/리포지토리 인덱싱, `#file`/`@` 참조, 사용자 지정 지침).
- 권장되는 프롬프트 구조를 숙지하십시오: **포괄적으로 시작해 구체화하기**, **시작과 끝**에 핵심 요구사항 배치하기, 복잡한 작업을 더 단순한 하위 작업으로 나누기, 예시 제공하기.
- Chat 설정을 바꾸지 않고도 관련 인접 파일을 열어 두고 설명적인 식별자를 사용하는 것만으로 인라인 자동 완성이 개선되는 이유를 이해하십시오.
:::

## 요약

- Copilot은 주변 코드(FIM), 활성 파일명, 열린 에디터 탭, 워크스페이스 인덱스, 명시적 파일 참조에서 자동으로 컨텍스트를 수집합니다.
- 잘 구조화된 프롬프트는 포괄적인 목표로 시작해 구체적인 제약을 뒤따라 제시하고, 핵심 규칙을 시작과 끝에 배치합니다.
- 복잡한 작업을 작은 단계로 분해하고 함수와 타입 이름을 명확하게 지으면 정밀도가 높은 코드를 얻을 수 있습니다.
- 인라인 코딩 중에는 무관한 탭을 닫고 핵심 스키마나 인터페이스 파일을 열어 두어 컨텍스트 노이즈를 방지합니다.

---
id: ghc-l-5.2b
exam: github-copilot
exam_version: skills measured as of August 7, 2026
objective_ids:
- ghc-5.2
lang: ko
title: 보안 개선 및 성능 최적화
summary: GitHub Copilot을 사용하여 일반적인 취약점을 탐지 및 수정하고, 알고리즘 병목 지점을 최적화하며, AI 제안에 CodeQL과 벤치마킹을 결합합니다.
origin: ai-draft
sources:
- url: https://docs.github.com/en/copilot/tutorials/copilot-cookbook/analyze-security/find-vulnerabilities
  title: Finding existing vulnerabilities in code (GitHub Docs)
  checked: 2026-12-18
  expect:
  - cross-site scripting
  - sql injection
  - code scanning
- url: https://docs.github.com/en/copilot/tutorials/copilot-cookbook/refactor-code/refactor-for-optimization
  title: Refactoring for performance optimization (GitHub Docs)
  checked: 2026-12-18
  expect:
  - performance bottlenecks
  - hashmaps
  - non-deterministic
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
사내 분석 포털의 릴리스 전 감사에서 리뷰어들이 두 가지 문제를 발견합니다. 검색 핸들러가 쿼리 매개변수를 문자열 연결로 조합해 SQL을 만들고 사용자 이름을 `innerHTML`로 렌더링하고 있으며, 배치 리포팅 엔드포인트는 중첩 루프와 반복된 데이터베이스 조회 때문에 10,000건 처리에 14초가 걸립니다. 여러분은 GitHub Copilot을 사용하여 일반적인 보안 취약점을 찾아 수정하고 성능 병목을 최적화하는 동시에, 모든 변경 사항을 결정적인 보안 스캔과 벤치마크로 뒷받침해야 합니다.
:::

## 알아야 할 핵심 내용

### Copilot으로 보안 문제 식별 및 해결하기

새로 유입되는 애플리케이션 결함의 대부분은 잘 알려진 유형에 속합니다: **크로스 사이트 스크립팅(XSS)**, **SQL 인젝션(SQL injection)**, **크로스 사이트 요청 위조(CSRF)**, 하드코딩된 시크릿, 안전하지 않은 역직렬화, 권한 검사 누락 등입니다. GitHub Copilot Chat과 Copilot 코드 리뷰는 개발자가 이러한 패턴을 빠르게 포착하고 안전한 API로 다시 작성하도록 돕습니다.

- **SQL 인젝션**: 쿼리의 문자열 연결이나 템플릿 보간을 **파라미터화된 쿼리(parameterized queries)**(`$1`, `?` 또는 ORM 바인드 매개변수)로 교체합니다.
- **크로스 사이트 스크립팅(XSS)**: 안전하지 않은 DOM 싱크(`innerHTML`, `dangerouslySetInnerHTML`)를 안전한 텍스트 할당(`textContent`)이나 프레임워크 이스케이프 템플릿으로 바꾸고, 신뢰할 수 없는 입력을 검증 및 정제(sanitize)합니다.
- **시크릿 및 구성 강화**: 하드코딩된 키나 토큰을 환경 변수 또는 시크릿 관리자로 옮기고, TLS 검증을 강제하며, 사용자 리소스에 접근하기 전에 최소 권한 검사를 적용합니다.

중요한 GH-300 시험 경계 사항: GitHub는 Copilot Chat이 일반적인 취약점을 찾고 수정하는 데 도움을 주지만, **포괄적인 보안 분석을 위해 Copilot Chat에만 의존해서는 안 된다**고 명시합니다. Copilot의 수정 사항은 항상 결정적인 **GitHub code scanning (CodeQL)**, **Dependabot**, **secret scanning**과 함께 사용해야 합니다.

### 성능 최적화 제안하기

기존 코드가 모든 기능 테스트를 통과하더라도 다음과 같은 이유로 프로덕션 규모에서는 실패할 수 있습니다.

- **비효율적인 알고리즘 복잡도**: **해시맵/딕셔너리**(`O(1)` 조회)나 수학적 체(sieve) 알고리즘으로 실행 시간을 크게 줄일 수 있는 구간에서 중첩 루프가 제곱 시간 `O(n^2)` 스캔을 유발하는 경우입니다.
- **중복 연산 및 N+1 쿼리**: 루프 내부에서 변하지 않는 값을 매번 다시 계산하거나, 일괄 조회(batching)나 `JOIN` 대신 루프 반복마다 SQL 쿼리를 한 번씩 실행하는 경우입니다.
- **과도한 메모리 할당**: 스트리밍 이터레이터나 버퍼드 라이터로 충분한 작업인데도 메모리에 거대한 배열을 만들거나 거대한 문자열을 계속 이어 붙이는 경우입니다.

Copilot에 성능 최적화를 요청할 때는 **전후 측정치**(실행 시간 측정, 프로파일러 출력 또는 `EXPLAIN ANALYZE` 쿼리 실행 계획)를 요구하고 엣지 케이스 동작이 동일하게 유지되는지 검증해야 합니다.

| 집중 영역 | 전형적 결함 | Copilot 개선 패턴 | 필수 결정적 파트너 |
| --- | --- | --- | --- |
| 프론트엔드 JS의 XSS | `el.innerHTML = "Hi " + name` | `el.textContent` 또는 안전한 DOM 구성으로 전환 | CodeQL JS/TS 분석 및 XSS 단위 테스트 |
| SQL 인젝션 | `"SELECT ... WHERE id = " + id` | 파라미터화된 쿼리 플레이스홀더 + 입력 검증 | CodeQL 오염 추적 및 부정 SQLi 테스트 |
| 루프 내 선형 스캔 | `O(n^2)` 중첩 배열 멤버십 검사 | `O(1)` 조회를 위해 `Set` 또는 해시맵(`dict`)으로 색인화 | 벤치마크 비교 + 동등성 테스트 |
| N+1 데이터베이스 쿼리 | `for` 루프 내부에서 자식 레코드 조회 | 단일 일괄 `WHERE id IN (...)` 또는 `JOIN` 쿼리 | 데이터베이스 `EXPLAIN ANALYZE` + 통합 테스트 |
| 소수 / 연산 핫스팟 | 항목마다 단순 나눗셈 반복 | 에라토스테네스의 체 또는 메모이제이션으로 사전 계산 | 타이밍 하니스 + 기준선 대비 동등성 확인 |

## 실무 작동 방식

시나리오의 두 문제를 순서대로 해결해 봅시다. 먼저 보안을 강화하고, 이어서 측정 가능한 성능 리팩터링을 수행합니다.

### 1단계: XSS 및 SQL 인젝션 해결

안전하지 않은 JavaScript DOM 렌더러와 Node SQL 핸들러가 주어졌을 때를 살펴봅니다.

```javascript
// Unsafe before
function displayUser(name) {
  const el = document.getElementById("user-banner");
  el.innerHTML = `Welcome, ${name}`;
}

async function getUserInvoices(db, userId) {
  return db.query(`SELECT id, total_cents FROM invoices WHERE user_id = '${userId}'`);
}
```

`#file`로 파일을 첨부하여 Copilot Chat에 질문합니다.

```text
Analyze #file:src/portal.js for security vulnerabilities (XSS, SQL injection, missing validation).
Explain each vulnerability briefly and provide a hardened version using safe DOM APIs and parameterized SQL queries without changing valid output.
```

Copilot은 `innerHTML`을 `textContent`로 교체하여 HTML/스크립트 인젝션을 무력화하고, 템플릿 문자열 보간을 파라미터화된 쿼리 바인딩으로 변환하는 방안을 제안합니다.

```javascript
// Hardened after
function displayUser(name) {
  const el = document.getElementById("user-banner");
  el.textContent = `Welcome, ${name}`;
}

async function getUserInvoices(db, userId) {
  return db.query("SELECT id, total_cents FROM invoices WHERE user_id = $1", [userId]);
}
```

CodeQL 스캔(또는 GitHub Actions 코드 스캐닝 워크플로)을 실행하고, `name`으로 `<img src=x onerror=alert(1)>`, `userId`로 `' OR '1'='1`을 전달하는 회귀 테스트를 추가하여 수정 사항을 확정하십시오.

### 2단계: 연산 또는 조회 핫스팟 최적화

리포팅 스크립트가 중첩 리스트 멤버십 검사(`if tx.account_id in flagged_list`)를 사용해 50,000건의 거래 레코드를 20,000건의 플래그 지정 계정 ID와 대조하면서 제곱 시간이 걸린다고 가정합니다. 프로파일링 컨텍스트와 엄격한 동등성 제약 조건을 포함해 Copilot에 프롬프트를 작성하십시오.

```text
Optimize #file:reports/match_flagged.py for time complexity while preserving exact output order and return schema.
Include a short timing harness using `time.perf_counter()` so I can verify speedup on 50,000 records.
```

Copilot은 `flagged_list`를 Python `set`(해시맵 조회)이나 딕셔너리로 변환하여 매칭 복잡도를 `O(n * m)`에서 `O(n + m)`으로 줄입니다. 최적화 전후로 벤치마크 하니스를 실행하고 동일한 테스트 입력에 대해 직렬화된 출력을 비교하여, 더 빨라진 코드가 완전히 동일한 결과를 내는지 입증하십시오.

### 진단 예시: 보안 정확성과 성능을 구분하기

포털 예제에는 두 가지 검토 대상이 있다. displayUser에서는 신뢰할 수 없는 텍스트가 textContent로 할당되고 렌더링 결과가 일반 텍스트로 남는지 확인한다. getUserInvoices에서는 쿼리에 placeholder가 있고 userId가 바인딩된 값으로 전달되는지 확인한다. 테스트는 바뀐 경계를 실행하고 동작을 확인해야 한다. Copilot에 안전하게 만들라고 요청하는 것만으로는 어떤 취약점이 해결됐는지 알 수 없다. 테스트 입력은 합성 데이터로 유지한다.

성능 근거는 다르다. 중첩된 소속 검사 예제에서는 set 조회를 고려할 수 있지만 결과는 요구된 출력 순서와 중복을 보존해야 한다. 반복되는 계정 ID와 알려진 순서를 포함한 결정적 fixture를 만들고 같은 입력으로 기존 구현과 제안된 구현을 실행한 뒤 전체 출력을 비교한다. 결과가 동등하다는 것을 확인한 다음에만 시간을 기록한다. 더 빠른 결과가 중복을 누락하면 허용 가능한 최적화가 아니다. 측정된 문제가 반복 데이터베이스 조회라면 관련 없는 루프를 바꾸지 말고 쿼리 패턴을 기록해 쿼리 수나 제공된 계획을 비교한다.

Copilot의 제안은 보안 또는 성능 게이트가 아니라 제안일 뿐이다. CodeQL 코드 스캔과 관련 회귀 테스트 등 수업에 명시된 결정적 검사를 실행한다. 유효한 입력의 동작을 바꿀 수 있으므로 유효성 검사와 오류 처리의 변경 사항을 검토한다. 각 테스트와 수정 사항의 연관성이 드러나도록 diff를 작게 유지하고 다른 검토자가 비교를 재현할 수 있게 측정 조건을 기록한다.

:::predict 근거: set 기반 재작성은 더 빠르지만 원래 결과에 두 번 나오는 계정 ID의 두 번째 항목을 출력에서 누락한다. 속도만으로 팀이 이 최적화를 수락해도 되는가?
아니다. 중복은 관찰 가능한 동작이며 수업에서는 출력 동등성을 요구한다. 중복 수와 순서를 보존하고 동일한 입력의 전체 출력을 비교한 다음에만 시간 측정을 근거로 사용한다. XSS와 SQL 변경에 대한 보안 스캔은 별도로 실행한다.
:::

```oca-lab
{
  "id": "ghc-5-2b-secure-measured-review",
  "type": "branch",
  "title": "수정 및 최적화 근거 검토하기",
  "prompt": "합성 검토 사례: DOM 렌더러가 textContent를 통해 사용자 이름을 할당하고 쿼리는 바인딩 placeholder를 사용한다. set 기반 최적화는 더 빠르지만 중복 계정 ID 하나를 제거하고 결과 순서를 바꾼다. 보안 확인 방법을 고른 다음 최적화가 수락 가능한지 판단한다.",
  "trademark": "합성 팀 근거를 사용한 GitHub Copilot 워크플로 예시 연습.",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "두 보안 변경을 가장 잘 확인하는 단계는 무엇인가?",
      "choices": [
        {
          "label": "안전한 DOM 할당과 바인딩 매개 변수를 확인한 다음 관련 테스트와 코드 스캔을 실행한다.",
          "verdict": "best",
          "outcome": "두 수정 패턴을 확인하고 검토와 결정적 근거를 함께 사용한다.",
          "explain": "변경된 경계에서 각 수정을 확인한다.",
          "next": "second"
        },
        {
          "label": "Copilot의 설명을 두 문제 모두 해결됐다는 증거로 수락한다.",
          "verdict": "avoid",
          "outcome": "설명만으로는 변경된 DOM 및 쿼리 경계를 테스트할 수 없다.",
          "explain": "코드를 검토하고 결정적 검사를 실행한다."
        },
        {
          "label": "두 함수를 벤치마크해 속도를 보안 결과로 사용한다.",
          "verdict": "avoid",
          "outcome": "시간 측정은 XSS 처리나 매개 변수화를 확인하지 않는다.",
          "explain": "보안 근거와 성능 근거를 분리한다."
        }
      ]
    },
    "second": {
      "prompt": "재작성한 코드는 더 빠르지만 중복을 제거하고 순서를 바꾼다. 검토자는 어떻게 결론 내려야 하는가?",
      "choices": [
        {
          "label": "벤치마크가 향상됐으므로 수락한다.",
          "verdict": "avoid",
          "outcome": "더 빠른 결과가 요구된 관찰 가능 출력을 보존하지 않는다.",
          "explain": "속도가 출력 동등성보다 우선할 수는 없다."
        },
        {
          "label": "변경된 출력을 유지하고 동등성 테스트를 삭제한다.",
          "verdict": "avoid",
          "outcome": "테스트를 제거하면 회귀를 해결하는 대신 숨기게 된다.",
          "explain": "요구된 동작을 어서션으로 유지한다."
        },
        {
          "label": "전체 출력 동등성을 회복할 때까지 수정한 다음 다시 벤치마크한다.",
          "verdict": "best",
          "outcome": "수업에서는 속도를 측정하면서 순서와 원소 수를 보존하도록 요구한다.",
          "explain": "동일한 입력에서 전체 출력을 비교한다."
        }
      ]
    }
  }
}
```

:::warning 흔한 실수
- **Copilot Chat 보안 리뷰를 CodeQL의 대체재로 취급하기**: Chat은 컨트롤러, 미들웨어, ORM을 가로지르는 다중 파일 오염 흐름을 놓칠 수 있으므로 항상 전용 SAST와 시크릿 스캐닝을 실행해야 합니다.
- **벤치마킹 없이 "최적화된" 코드 수락하기**: LLM이 제안한 미세 최적화는 때때로 실제 병목은 건드리지 못한 채 메모리를 *더* 할당하거나 가독성만 해칠 수 있으므로 반드시 전후를 측정하십시오.
- **성능 리팩터링 중 미묘한 동작 깨뜨리기**: 순서와 중복 개수(cardinality)를 보존하도록 Copilot에 요청하지 않으면 리스트를 `set`으로 바꿀 때 중복 항목이 조용히 사라지거나 순회 순서가 바뀔 수 있습니다.
- **AI 생성 수정 사항이 비결정적일 수 있음을 잊기**: 같은 보안 프롬프트를 두 번 실행하면 서로 다른 검증 라이브러리가 나올 수 있으므로, 선호하는 정제 도구는 `.github/copilot-instructions.md`에 표준화해 두십시오.
- **프로파일링 전에 최적화하기**: 인덱스가 없는 SQL 쿼리는 방치한 채 콜드 스타트 코드만 고치는 것은 시간 낭비이므로, 먼저 프로파일러나 `EXPLAIN` 출력을 프롬프트에 붙여 넣으십시오.
:::

:::exam-lens 시험 핵심 포인트
- 파라미터화된 쿼리, 안전한 DOM API, 입력 검증을 사용해 Copilot이 **XSS**, **SQL 인젝션**, **CSRF**, 하드코딩된 시크릿 같은 일반적인 보안 취약점을 탐지하고 수정하는 방법을 파악하십시오.
- Copilot Chat 보안 점검의 경계를 아십시오: 개선 작업에는 도움을 주지만, 철저한 보안 분석을 위해서는 **GitHub code scanning (CodeQL)**이 반드시 필요합니다.
- 벤치마킹과 동등성 테스트를 기반으로 Copilot을 **성능 최적화**(중첩 루프를 해시맵/세트로 교체, 중복 연산 제거, 알고리즘 효율 개선)에 적용하십시오.
:::

## 요약

- GitHub Copilot은 XSS와 SQL 인젝션 같은 흔한 결함을 식별하고 `textContent`나 파라미터화된 쿼리 같은 구체적인 수정안을 제안합니다.
- 포괄적인 보안 보증을 위해서는 여전히 Copilot과 함께 결정적인 코드 스캐닝(CodeQL), Dependabot, 시크릿 스캐닝이 필요합니다.
- 성능 핫스팟의 경우 프로파일러나 타이밍 컨텍스트를 제공하면 Copilot이 더 나은 자료구조(해시맵, 세트)와 알고리즘 개선안을 추천합니다.
- 최적화 전후에는 항상 벤치마크를 측정하고 자동화 테스트로 출력 동등성을 검증하십시오.

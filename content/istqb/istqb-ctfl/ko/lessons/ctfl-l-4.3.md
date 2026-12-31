---
id: ctfl-l-4.3
exam: istqb-ctfl
exam_version: "CTFL Syllabus v4.0.1 (2024-09-15)"
objective_ids: [ctfl-4.3]
lang: ko
title: "화이트박스 테스트: 문장 커버리지, 브랜치 커버리지, 실용적 가치"
summary: "제어 흐름 그래프로 문장 및 브랜치 테스트를 설명하고, 브랜치 커버리지 100%가 문장 커버리지 100%를 보장하지만 그 반대는 아님을 증명하며, 화이트박스 테스트의 강점과 사각지대를 평가하고 Python에서 전체 브랜치 커버리지를 달성하는 연습을 합니다."
origin: ai-draft
sources:
  - url: https://coverage.readthedocs.io/en/latest/branch.html
    title: "Branch coverage documentation (coverage.py)"
    checked: '2026-12-30'
    expect:
      - branch coverage
      - statement
      - exit
  - url: https://coverage.readthedocs.io/en/latest/
    title: "coverage.py overview documentation"
    checked: '2026-12-30'
    expect:
      - code coverage
      - branch coverage
      - coverage.py
  - url: https://csrc.nist.gov/glossary/term/white_box_testing
    title: "White box testing glossary term (NIST CSRC)"
    checked: '2026-12-30'
    expect:
      - white box testing
      - internal
review:
  expert: { by: '', date: '' }
  second: { by: '', date: '' }
status: draft
---

:::brief 세금 장애 직전 100% 녹색으로 표시된 청구 대시보드
SaaS 엔지니어링 팀은 pull request 병합 전에 CI에서 라인 커버리지 100%를 요구합니다. 개발자는 `tax_rate = 0`으로 초기화하고 `if is_taxable:`에서 주 세율을 가져오는 도우미 함수를 작성하지만 `else` 분기는 두지 않은 채 `net_amount`로 나눕니다. 테스트 하나가 `is_taxable = True`와 `net_amount = 100`을 전달하면 모든 실행 가능 줄이 초록색이 되어 문장 커버리지가 100%가 됩니다. 면세 비영리 단체가 주문하자 실행되지 않은 암묵적 `False` 분기에서 반올림 결함이 운영 환경에 드러납니다.
:::

## 문장 테스트와 문장 커버리지 (FL-4.3.1)

화이트박스 테스트(구조 기반 기법이라고도 함)는 외부 명세에만 의존하지 않고 코드의 **내부 구조**를 분석합니다. CTFL v4.0 기초 수준의 핵심 코드 기반 기법은 **문장 테스트**와 **브랜치 테스트**입니다. MC/DC나 신경망 커버리지 같은 안전 필수 분야의 엄격한 기준은 기초 수준 범위에 포함되지 않습니다. 문장 테스트의 **커버리지 항목**은 테스트 대상 안의 **실행 가능한 문장**입니다. 선언, 주석, 빈 줄은 실행 가능한 문장이 아닙니다. 커버리지는 적어도 한 번 실행된 문장 수를 전체 실행 가능한 문장 수로 나누어 계산합니다.

```text
Statement Coverage (%) = (Exercised executable statements / Total executable statements) * 100
```

문장 커버리지 100%는 모든 실행 가능한 문장이 한 번 이상 실행됐다는 뜻입니다. 도달했을 때 항상 예외를 내는 구문 또는 논리 결함은 드러날 수 있습니다.

### 100% 문장 커버리지로도 놓치는 문제

문장 커버리지 100%는 유용하지만 결함이 없음을 보장하지 않습니다. `ratio = total / count`는 `count = 4`일 때 문제없이 실행되어 커버리지 100%를 만들 수 있지만, `count = 0`일 때의 0 나누기 오류는 드러나지 않습니다. 또한 `if`에 `else`가 없으면 조건을 `True`로 만드는 테스트 하나로 모든 줄을 실행할 수 있어도 `False`일 때의 동작은 시험하지 않을 수 있습니다.

:::predict 세 줄 함수 `fee = 5`, `if amount < 50: fee = fee + 10`, `return fee`를 생각해 봅시다. 테스트 하나가 `amount = 20`으로 함수를 호출하면 문장 커버리지는 얼마일까요?
**문장 커버리지 100%입니다.** `amount = 20`일 때 실행 가능한 모든 줄이 실행됩니다. 하지만 암묵적인 거짓 경로인 `amount >= 50`은 전혀 실행하지 않아 결정 논리의 절반을 시험하지 않은 상태로 남깁니다.
:::

## 브랜치 테스트와 브랜치 커버리지 (FL-4.3.2)

결정 결과를 모델링하려면 화이트박스 테스터는 코드를 **제어 흐름 그래프(CFG)**로 나타냅니다. 노드는 문장의 기본 블록을, 방향 간선은 제어 전이를 나타냅니다. **브랜치**는 CFG의 두 노드 사이에서 제어가 이동하는 것입니다. 무조건 브랜치는 결정 없이 이어지는 흐름입니다. 조건 브랜치는 `if ... then` 또는 `if ... else`의 `True`와 `False`, `switch` 또는 `match`의 각 `case`와 기본 분기, 루프 진입 또는 계속 실행과 종료처럼 결정 결과에 따라 달라집니다. 브랜치 테스트의 커버리지 항목은 CFG의 브랜치입니다.

```text
Branch Coverage (%) = (Exercised branches / Total branches) * 100
```

브랜치 커버리지 100%는 무조건 및 조건 제어 전이가 각각 한 번 이상 실행됐다는 뜻입니다.

### 브랜치 커버리지 100%가 문장 커버리지 100%를 보장하는 이유

두 지표에는 포함 관계가 있습니다. **브랜치 커버리지 100%는 문장 커버리지 100%를 보장하지만, 문장 커버리지 100%는 브랜치 커버리지 100%를 보장하지 않습니다.** 도달 가능한 각 실행 가능 문장은 적어도 하나의 브랜치를 통해 도달하는 CFG 노드 안에 있습니다. 모든 브랜치를 통과하면 모든 노드에 들어가므로 도달 가능한 모든 문장도 실행합니다. 반대 방향은 성립하지 않습니다. `else` 본문이 없는 조건은 빈 분기에 실행할 추가 문장이 없으므로 문장 커버리지는 100%여도 브랜치 커버리지는 50%에 머물 수 있습니다.

| 커버리지 항목 | 문장 커버리지 | 브랜치 커버리지 |
|---|---|---|
| 측정 대상 | 실행 가능한 문장 | 조건 및 무조건 제어 흐름 전이 |
| 암묵적인 빈 `else` 확인 | 아니요 | 예 |
| 상대 관계 | 더 약하며 다른 기준을 포함하지 않음 | 100%이면 문장 100%를 보장 |
| 데이터 의존 결함(예: `/ 0`) 보장 탐지 | 아니요 | 아니요 |
| 모든 경로 조합 보장 | 아니요 | 아니요 |
| 일반 도구 | `coverage.py`, JaCoCo, Istanbul/c8 | `coverage.py --branch`, JaCoCo, Istanbul/c8 |

### 문장 커버리지와 브랜치 커버리지 비교 예

다음 할인 함수에는 독립적인 `if` 문 두 개가 있습니다. 첫 조건은 주문 금액, 두 번째 조건은 회원 여부를 검사합니다.

```python
def apply_discount(amount, is_member):
    discount = 0             # S1
    if amount >= 100:        # S2 (decision D1: True -> S3, False -> S4)
        discount = 10        # S3
    if is_member:            # S4 (decision D2: True -> S5, False -> S6)
        discount = discount + 5  # S5
    return discount          # S6
```

첫 결정 `amount >= 100`에는 `D1_T`(S3으로 이동)와 `D1_F`(S3을 건너뛰어 S4로 이동)가 있습니다. 두 번째 결정 `is_member`에는 `D2_T`(S5로 이동)와 `D2_F`(S5를 건너뛰어 S6으로 이동)가 있습니다. 조건 브랜치는 총 **4개**입니다.

| 테스트 케이스 | 실행 문장 (6개 중) | 문장 커버리지 | 실행 브랜치 (4개 중) | 브랜치 커버리지 |
|---|---|---|---|---|
| `TC1: (120, True)` | S1, S2, S3, S4, S5, S6 | 100% (6/6) | D1_T, D2_T | 50% (2/4) |
| `TC2: (80, False)` | S1, S2, S4, S6 | 66.7% (4/6) | D1_F, D2_F | 50% (2/4) |
| **TC1 + TC2 결합** | S1부터 S6까지 | **100%** (6/6) | D1_T, D1_F, D2_T, D2_F | **100%** (4/4) |

TC1 하나로 문장 커버리지 100%를 얻을 수 있고, 브랜치 커버리지 100%에는 TC1과 TC2 두 케이스가 최소로 필요합니다. 그래도 `(120, False)`와 `(80, True)` 같은 경로 조합은 시험하지 않았으므로 특정 조합에서만 나타나는 결함은 놓칠 수 있습니다.

### 문장 커버리지와 브랜치 커버리지 요약

| 차원 | 문장 커버리지 | 브랜치 커버리지 |
|---|---|---|
| 커버리지 항목 | 실행 가능한 문장 | 조건 및 무조건 제어 흐름 전이 |
| 암묵적 빈 `else` 확인 | 아니요 | 예 |
| 포함 관계 | 더 약함 | 100%이면 문장 100% 보장 |
| 데이터 의존 결함 탐지 보장 | 아니요 | 아니요 |
| 모든 경로 조합 보장 | 아니요 | 아니요 |
| 일반 도구 | `coverage.py`, JaCoCo, Istanbul/c8 | `coverage.py --branch`, JaCoCo, Istanbul/c8 |

## Python 실습: 브랜치 커버리지 100% 달성

아래 스크립트는 두 조건 판정(`amount >= 100`과 `is_member`)이 각각 `True` 및 `False` 브랜치를 모두 실행했는지 추적합니다. 현재 `cases` 목록에는 테스트 케이스가 하나만 있어 브랜치 4개 중 2개(50%)가 실행됩니다. `cases` 목록에 최소 테스트 케이스 하나를 추가해 브랜치 4개 모두(100%) 실행되도록 하세요.

```oca-lab
{
  "id": "ctfl-l-4-3-branch-cov",
  "type": "code",
  "lang": "python",
  "file": "branch_cov.py",
  "title": "최소 테스트 입력으로 브랜치 커버리지 100% 달성",
  "prompt": "cases 목록에 테스트 케이스 하나를 추가해 amount >= 100과 is_member가 각각 True 및 False 브랜치를 모두 실행하고 4 100을 출력하세요.",
  "trademark": "ISTQB는 International Software Testing Qualifications Board의 등록 상표입니다. OpenCert Academy는 독립 기관이며 ISTQB와 제휴하거나 ISTQB의 보증을 받지 않습니다.",
  "hint": "[120, True]를 유지하고 cases에 [80, False]를 추가해 두 조건 결정의 True와 False 결과를 모두 실행하세요.",
  "starter": "def hit_amount(amount):\n    if amount >= 100:\n        return 1\n    return 0\n\ndef hit_member(is_member):\n    if is_member:\n        return 1\n    return 0\n\na_true = 0\na_false = 0\nm_true = 0\nm_false = 0\n# TODO: add a second [amount, is_member] pair for the False outcomes\ncases = [[120, True]]\nfor c in cases:\n    if hit_amount(c[0]) == 1:\n        a_true = 1\n    else:\n        a_false = 1\n    if hit_member(c[1]) == 1:\n        m_true = 1\n    else:\n        m_false = 1\n\ncovered = a_true + a_false + m_true + m_false\nprint(covered, int(covered * 100 / 4))\n",
  "diagnostics": [
    {
      "match": "TODO",
      "why": "두 번째 테스트 케이스를 cases에 추가한 뒤 TODO 주석을 제거하세요."
    }
  ],
  "tests": [
    {
      "name": "브랜치 4개 중 4개에 도달합니다(100%)",
      "expectOutput": "4 100",
      "okMsg": "조건 브랜치 4개를 모두 실행했습니다(브랜치 커버리지 100%).",
      "failMsg": "예상 출력은 '4 100'입니다. amount < 100이고 is_member가 False인 테스트 케이스를 추가하세요."
    },
    {
      "name": "hit_member 함수를 사용합니다",
      "mustMatch": "hit_member\\(c\\[1\\]\\)",
      "failMsg": "covered = 4로 고정하지 말고 hit_member(c[1])을 호출하세요."
    }
  ]
}
```

## 화이트박스 테스트의 더 넓은 가치와 한계 (FL-4.3.3)

화이트박스 테스트는 세 가지 뚜렷한 장점이 있습니다. 명세가 약하거나 오래되어도 실제 구현의 분기, 루프, 오류 처리기를 분석할 수 있습니다. 블랙박스 테스트만 실행하면 소스 코드가 실제로 얼마나 실행됐는지 알 수 없지만 커버리지 도구는 실행되지 않은 줄과 브랜치를 알려 주어 추가 테스트가 필요한 지점을 드러냅니다. 실행 가능한 빌드가 아직 없어도 의사 코드, 설계 흐름도, 아직 컴파일할 수 없는 코드를 검토하며 정적으로 적용할 수 있습니다.

구조적인 사각지대는 **누락 결함**입니다. 요구사항에 해외 주문 5% 추가 요금이 있지만 개발자가 해당 `if` 문을 아예 작성하지 않았다면 커버리지 도구는 빠진 기능 위에서도 100%를 표시할 수 있습니다. 그래서 화이트박스와 블랙박스 기법은 하나의 테스트 전략에서 함께 사용해야 합니다.

:::warning 의미 있는 단언 없이 100% 커버리지만 추구하면 보여주기식 테스트가 됩니다
반환값, 예외 또는 부수 효과를 확인하지 않고 모든 브랜치만 실행하면 브랜치 커버리지 100%와 결함 탐지 0건이 함께 나올 수 있습니다. 코드 커버리지는 **테스트하지 않은 영역**을 찾는 데 사용하고, 강한 단언과 위험 기반 블랙박스 검사를 대신하게 두지 않습니다.
:::

:::exam-lens CTFL v4.0 4.3 핵심
- 문장 커버리지는 실행된 문장을, 브랜치 커버리지는 제어 흐름의 각 결과를 셉니다.
- **브랜치 100%는 문장 100%를 보장**하지만 문장 100%는 브랜치 100%를 보장하지 않습니다.
- **누락 결함**을 기억하세요. 화이트박스 테스트는 코드에 **있는 것**을 살피므로 완전히 **빠진 요구사항**을 찾기 어렵습니다.
- 의사 코드나 아직 준비되지 않은 코드의 리뷰에서 드라이 런을 수행하는 등 화이트박스 추론은 정적으로도 쓸 수 있습니다.
- CFG의 최소 테스트 케이스 문제에서는 `if` 블록이 **순차적**인지(참 결과끼리, 거짓 결과끼리 두 테스트로 묶을 수 있음) 아니면 **중첩**인지(서로 다른 각 분기를 세어야 함) 주의해서 추적합니다.
:::

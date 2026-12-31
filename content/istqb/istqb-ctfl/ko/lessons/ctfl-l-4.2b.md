---
id: ctfl-l-4.2b
exam: istqb-ctfl
exam_version: "CTFL Syllabus v4.0.1 (2024-09-15)"
objective_ids: [ctfl-4.2]
lang: ko
title: "결정 테이블 테스트: 전체, 축약, 제한 입력 및 확장 입력 테이블"
summary: "제한 입력과 확장 입력 결정 테이블로 복합 비즈니스 규칙을 모델링하고, 불가능한 규칙을 제거하고 중복 열을 축약하며, 실행 가능한 규칙을 기준으로 커버리지를 계산하고 결제 정책을 실습합니다."
origin: ai-draft
sources:
  - url: https://istqb.org/certifications/certified-tester-foundation-level-ctfl-v4-0/
    title: "Certified Tester Foundation Level (CTFL) v4.0 Overview (ISTQB)"
    checked: '2026-12-30'
    expect:
      - Certified Tester Foundation Level (CTFL) v4.0
      - Test Analysis
  - url: https://csrc.nist.gov/glossary/term/black_box_testing
    title: "Black box testing glossary term (NIST CSRC)"
    checked: '2026-12-30'
    expect:
      - black box testing
      - functional
  - url: https://csrc.nist.gov/glossary/term/validation
    title: "Validation glossary term (NIST CSRC)"
    checked: '2026-12-30'
    expect:
      - validation
      - confirmation
review:
  expert: { by: '', date: '' }
  second: { by: '', date: '' }
status: draft
---

:::brief 연말 결제에서 조용히 충돌한 프로모션
전자상거래 팀은 로열티 회원 10% 할인, `$100` 이상 주문 무료 배송, 플래시 세일 상품과 회원 할인 중복 금지라는 세 가지 프로모션 티켓을 따로 정의했습니다. 세 규칙을 한 곳에서 함께 정리하지 않았습니다. 출시 주말에 로열티 회원이 플래시 세일 전자제품을 `$120`어치 구매했고 금지된 할인과 무료 특급 배송을 모두 받았습니다. 손실이 커져 재무팀이 프로모션을 중단했습니다. 결정 테이블은 복잡한 문장 규칙을 하나의 명확한 행렬로 바꾸어 빠졌거나 충돌하는 조합을 드러냅니다.
:::

## 결정 테이블 테스트를 사용하는 경우 (FL-4.2.3)
동등 분할과 경계값 분석은 개별 필드와 범위에 적합합니다. 비즈니스 소프트웨어는 여러 조건의 조합에 따라 결과가 달라지는 경우가 많습니다. **결정 테이블 테스트**는 이런 요구사항을 위한 블랙박스 기법입니다. 위쪽 행에는 평가할 조건, 아래쪽 행에는 결과 동작을 놓습니다. 각 열은 조건값의 고유 조합과 실행해야 할 동작을 나타내는 결정 규칙입니다.

요구사항 분석 중 정적 테스트에도 유용합니다. 비어 있는 동작 칸은 누락을, 서로 다른 결과를 가진 중복 규칙은 모순을, 불가능한 열은 부정확한 문구를 드러냅니다.

### CTFL v4.0 표준 테이블 표기
| 구역 | 기호 | 의미 |
|---|---|---|
| 조건 | `T` | 참, 충족 |
| 조건 | `F` | 거짓, 불충족 |
| 조건 | `-` | 무관. 값이 동작 결과에 영향 없음 |
| 조건 | `N/A` | 불가능. 규칙에서 논리적으로 성립하거나 적용할 수 없음 |
| 동작 | `X` | 동작 실행 |
| 동작 | *(빈칸)* | 동작 실행 안 함 |
팀은 `Y`/`N`이나 `Yes`/`No` 같은 기호도 쓸 수 있지만 범례를 명확히 해야 합니다.

## 제한 입력과 확장 입력 결정 테이블
| 특성 | 제한 입력 테이블 | 확장 입력 테이블 |
|---|---|---|
| 조건값 | 불리언 `T`, `F`, `-`, `N/A` | 범위, 분할, `Gold`, `Silver`, `Guest` 같은 다중값 |
| 동작값 | `X` 또는 빈칸 | 할인율 `0%`, `10%`, `20%` 또는 배송 등급 `Standard`, `Express` |
| 전체 규칙 수 | 불리언 조건 n개일 때 `2^n` | 값 개수의 곱 `k1 * k2 * ... * kn` |
| 적합한 예 | 정책 플래그, 자격 관문, 접근 검사 | 등급 가격, 세율 구간, 배송 표 |

확장 입력 배송 테이블은 `Order total` 행 하나에 `< $50`, `$50 to $99`, `>= $100` 값을 둘 수 있습니다. 입력이 명확한 동등 분할이면 확장 입력 테이블이 간결합니다.

## 전체 결정 테이블과 축약 결정 테이블 예
불리언 조건 3개(C1 로열티 회원, C2 위험물 또는 대형 상품, C3 소계가 `>= $100`)면 전체 테이블 열은 `2^3 = 8`개입니다. 위험물이나 대형 상품에는 무료 배송 또는 특급 할인을 제공하지 않지만 적격 회원 할인은 적용합니다. 비위험 주문이 `$100` 이상이면 무료 배송이고, 로열티 회원은 소계와 관계없이 10% 할인입니다.

전체 테이블에서 C3 값만 달라도 결과가 같은 열을 합칠 수 있습니다. R1과 R2는 둘 다 할인과 일반 배송비를 적용하므로 C3을 `-`로 표시해 한 규칙으로 합칩니다. R5와 R6도 일반 배송비만 적용하므로 같은 방식으로 합칩니다. 그 결과 논리적 완전성을 잃지 않고 테스트 수를 8개에서 **6개**로 줄입니다. 공식 대수 최소화 알고리즘은 CTFL v4.0 범위 밖이므로 시험에서는 눈에 보이는 쌍을 직접 합칩니다.

### 전체 제한 입력 결정 테이블: 규칙 8개

불리언 조건 세 개의 모든 조합을 열로 펼치면 규칙은 `2^3 = 8`개입니다. 각 열은 한 조합과 그에 대응하는 동작을 나타냅니다. 먼저 전체 열을 만들어 빠진 조합이 없는지 확인한 다음, 결과 동작이 같은 열만 축약합니다.

| 조건 / 동작 | R1 | R2 | R3 | R4 | R5 | R6 | R7 | R8 |
|---|---|---|---|---|---|---|---|---|
| **C1: 로열티 회원인가?** | T | T | T | T | F | F | F | F |
| **C2: 위험물 또는 대형 상품인가?** | T | T | F | F | T | T | F | F |
| **C3: 소계가 $100 이상인가?** | T | F | T | F | T | F | T | F |
| **A1: 10% 할인 적용** | X | X | X | X | | | | |
| **A2: 무료 배송 제공** | | | X | | | | X | |
| **A3: 일반 배송비 부과** | X | X | | X | X | X | | X |

R1과 R2는 C3 값이 달라도 A1과 A3 동작이 같습니다. 따라서 C3을 `-`로 바꾸어 하나로 합칠 수 있습니다. R5와 R6도 C3과 관계없이 A3만 실행하므로 같은 방식으로 합칩니다.

### 축약 결정 테이블: 규칙 6개

이 사례에서는 결과가 같은 열 두 쌍을 무관 조건 `-`로 합쳐 규칙 수를 8개에서 6개로 줄입니다. 축약된 열은 원래 여러 조합을 대표하므로 테스트 설계에서 어느 조합이 포함됐는지 확인해야 합니다.

| 조건 / 동작 | R1+2 | R3 | R4 | R5+6 | R7 | R8 |
|---|---|---|---|---|---|---|---|
| **C1: 로열티 회원인가?** | T | T | T | F | F | F |
| **C2: 위험물 또는 대형 상품인가?** | T | F | F | T | F | F |
| **C3: 소계가 $100 이상인가?** | `-` | T | F | `-` | T | F |
| **A1: 10% 할인 적용** | X | X | X | | | |
| **A2: 무료 배송 제공** | | X | | | X | |
| **A3: 일반 배송비 부과** | X | | X | X | | X |

축약은 각 규칙의 모든 동작 결과가 같을 때만 유효합니다. 조건 조합 수가 줄어도 결과가 달라지는 위험물 예외나 회원 할인 규칙은 보존해야 합니다.

### 불가능 조합 처리
다른 결제 기능의 규칙이 "게스트 계정에는 로열티 등급을 부여할 수 없다"고 합시다. C1이 로그인 여부이고 C2가 활성 로열티 등급 여부라면 `(C1 = F, C2 = T)`는 논리적으로 불가능합니다. 해당 셀을 `N/A`로 표시하거나 실행 테스트 스위트에서 열 전체를 제거합니다. 유효한 입력으로 실행할 수 없으므로 불가능한 열은 커버리지 분모에서 제외합니다.

:::predict 불리언 조건 4개인 정책 표에는 전체 열 `2^4 = 16`개가 있습니다. 이 중 4개는 논리적으로 불가능합니다. 테스트가 서로 다른 실행 가능한 열 9개를 다루면 커버리지는 얼마입니까?
분모에는 실행 가능한 열만 셉니다. `16-4 = 12`개이므로 `9 / 12 * 100 = 75%`입니다. `9 / 16 = 56.25%`가 아닙니다.
:::

## 커버리지 계산과 지수적 증가
결정 테이블 테스트의 **커버리지 항목**은 실행 가능한 조건 조합을 담은 열입니다.

```text
Decision Table Coverage (%) = (Exercised feasible columns / Total feasible columns) * 100
```

커버리지 100%는 전체 실행 가능 테이블 또는 올바르게 축약한 테이블의 모든 열을 테스트 케이스 하나 이상으로 실행했다는 뜻입니다. 불리언 조건 수가 늘면 전체 테이블은 `2^n`으로 지수 증가합니다. 먼저 불가능 규칙을 제거하고 결과에 영향을 주지 않는 조건을 축약합니다.

| 불리언 조건 수 (`n`) | 전체 열 (`2^n`) | 실용적인 대응 |
|---:|---:|---|
| 3 | 8 | 실행 가능한 모든 열을 직접 테스트 |
| 4 | 16 | 불가능 규칙 제거, 무관 조건 축약 |
| 6 | 64 | 적극적으로 최소화하고 고위험 규칙 우선 |
| 10 | 1,024 | 독립된 하위 테이블로 분리하거나 위험 기반 선택 |

가격 규칙과 배송 규칙처럼 서로 독립된 큰 표를 작은 응집 표로 나누면 유지보수를 현실적으로 하면서 강한 커버리지를 유지할 수 있습니다.

## 결제 할인 및 배송 정책 규칙 평가 실습

실습에서는 결정 테이블의 조건 조합을 주문 사례에 적용하고, 각 실행 가능한 규칙에 맞는 할인과 배송 결과를 판단합니다. 먼저 조건을 확인한 뒤 일치하는 규칙을 찾아 결과를 점검합니다.

```oca-lab
{
  "id": "ctfl-l-4-2b-decision-policy",
  "type": "policy",
  "title": "결제 할인 및 배송 결정 규칙 평가기",
  "prompt": "로열티 회원의 일반 주문에는 할인과 무료 배송을 적용하고, 금액이 큰 게스트 주문에는 무료 배송을 제공하며, 위험물 배송과 게스트 회원 할인은 차단하도록 규칙을 설정하세요.",
  "trademark": "ISTQB는 International Software Testing Qualifications Board의 등록 상표입니다. OpenCert Academy는 독립 기관이며 ISTQB와 제휴하거나 ISTQB의 보증을 받지 않습니다.",
  "rules": [
    {
      "id": "r1-member-discount",
      "effect": "ALLOW",
      "subject": "loyalty_member",
      "action": "apply:Discount10",
      "resource": "Cart*",
      "enabled": true
    },
    {
      "id": "r2-member-free-ship",
      "effect": "ALLOW",
      "subject": "loyalty_member",
      "action": "ship:FreeStandard",
      "resource": "CartStandard",
      "enabled": false
    },
    {
      "id": "r3-guest-large-free-ship",
      "effect": "ALLOW",
      "subject": "guest_over100",
      "action": "ship:FreeStandard",
      "resource": "CartStandard",
      "enabled": false
    },
    {
      "id": "r4-block-hazardous-free",
      "effect": "DENY",
      "subject": "*",
      "action": "ship:FreeStandard",
      "resource": "CartHazardous",
      "enabled": false
    },
    {
      "id": "r5-legacy-guest-discount",
      "effect": "ALLOW",
      "subject": "guest_over100",
      "action": "apply:Discount10",
      "resource": "Cart*",
      "enabled": true
    }
  ],
  "requests": [
    {
      "label": "로열티 회원이 일반 장바구니를 구매합니다(10% 할인)",
      "subject": "loyalty_member",
      "action": "apply:Discount10",
      "resource": "CartStandard",
      "expect": "ALLOW",
      "explain": "활성 로열티 규칙 r1이 회원에게 10% 할인을 적용합니다."
    },
    {
      "label": "로열티 회원의 일반 장바구니가 $100 이상입니다(무료 배송)",
      "subject": "loyalty_member",
      "action": "ship:FreeStandard",
      "resource": "CartStandard",
      "expect": "ALLOW",
      "explain": "적격 로열티 주문에 무료 일반 배송을 제공하려면 r2를 활성화하세요."
    },
    {
      "label": "게스트의 일반 장바구니가 $100 이상입니다(무료 배송)",
      "subject": "guest_over100",
      "action": "ship:FreeStandard",
      "resource": "CartStandard",
      "expect": "ALLOW",
      "explain": "조건을 충족하는 게스트 장바구니에 무료 일반 배송을 제공하려면 r3를 활성화하세요."
    },
    {
      "label": "로열티 회원이 위험물 장바구니의 무료 배송을 요청합니다",
      "subject": "loyalty_member",
      "action": "ship:FreeStandard",
      "resource": "CartHazardous",
      "expect": "DENY",
      "explain": "위험물의 배송 혜택을 명시적 DENY 규칙이 우선 차단하도록 r4를 활성화하세요."
    },
    {
      "label": "게스트가 일반 장바구니의 로열티 10% 할인을 요청합니다",
      "subject": "guest_over100",
      "action": "apply:Discount10",
      "resource": "CartStandard",
      "expect": "DENY",
      "explain": "게스트가 회원 할인을 받지 못하도록 잘못 구성된 기존 규칙 r5를 비활성화하세요."
    }
  ]
}
```

해당 규칙 평가기는 명시적 `DENY`가 일치하는 `ALLOW`를 우선하도록 구성합니다. 하나라도 차단 규칙이 일치하면 요청은 거부되며, 일치하는 규칙이 없을 때도 기본 결과는 암묵적 `DENY`입니다. 각 요청을 조건 열에 대응시켜 규칙을 켜고 끄세요.


:::warning 부수 효과가 다른 규칙은 축약하지 마세요
두 열을 합치기 전에 로깅, 감사 알림, 오류 메시지를 포함해 **모든 동작 행**이 일치하는지 확인합니다. 기본 반환값은 같지만 이메일 알림이 다른 열을 합치면 결함이 숨습니다.
:::

:::exam-lens CTFL v4.0 FL-4.2.3 결정 테이블 주의점
- 불리언 조건 `n`개의 전체 크기는 **`2^n`**입니다. 불가능 열을 빼기 전에 계산을 확인합니다.
- 불가능한 규칙은 커버리지 분모에서 **제외**합니다. 축약 규칙 `-`가 합쳐진 두 열을 뜻하는지 확인합니다.
- **제한 입력**(`T`/`F`, `X`/빈칸)과 **확장 입력**(다중값 분할, 범위, 이름 있는 결과)을 구분합니다.
- 결정 테이블은 요구사항의 공백과 모순을 찾으므로 정적 검토와 동적 테스트 설계 모두에 유용합니다.
:::

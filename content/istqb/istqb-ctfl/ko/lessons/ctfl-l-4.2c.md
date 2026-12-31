---
id: ctfl-l-4.2c
exam: istqb-ctfl
exam_version: "CTFL Syllabus v4.0.1 (2024-09-15)"
objective_ids: [ctfl-4.2]
lang: ko
title: "상태 전이 테스트: 다이어그램, 상태 테이블, 커버리지 기준"
summary: "상태, 이벤트, 가드, 동작으로 시스템 수명 주기를 모델링하고 상태 다이어그램을 무효 전이를 드러내는 상태 테이블로 바꾸며, 모든 상태, 유효 전이(0-switch), 모든 전이 및 다중 전이 커버리지를 비교합니다."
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
  - url: https://csrc.nist.gov/glossary/term/verification
    title: "Verification glossary term (NIST CSRC)"
    checked: '2026-12-30'
    expect:
      - verification
      - confirmation
review:
  expert: { by: '', date: '' }
  second: { by: '', date: '' }
status: draft
---

:::brief 잘못된 상태 전이로 중복 환불 발생
온라인 상점은 주문을 `Draft`, `Paid`, `Shipped`, `Delivered` 상태로 관리하며 배송 전에는 `Cancel`을 허용합니다. 모바일 요청 시간이 초과된 동안 창고 직원이 소포를 `Shipped`로 표시한 뒤 고객이 취소를 두 번 누릅니다. API가 `Shipped` 상태에서 `Cancel`을 막지 않아 이미 배송 트럭에 실린 상품의 전액 환불이 발생합니다. 상태 전이 테스트는 유효 경로와 금지된 이동을 모두 모델링해 수명 주기 결함을 출시 전에 찾습니다.
:::

## 상태 전이 모델의 기본 요소 (FL-4.2.4)
소프트웨어 컴포넌트는 현재 입력뿐 아니라 **이력**에 따라 다르게 동작할 수 있습니다. 같은 `cancel()` 호출도 `Paid` 주문에서는 성공하고 `Delivered` 주문에서는 실패해야 합니다. 상태 전이 테스트는 다음 요소를 사용해 이력에 따른 동작을 모델링합니다.

- **상태**: 이벤트를 기다리는 시스템의 모드. 예: `Draft`, `Paid`, `Shipped`, `Delivered`, `Cancelled`.
- **이벤트**: 전이를 시작할 수 있는 외부 또는 내부 트리거. 예: `pay`, `ship`, `deliver`, `cancel`.
- **가드 조건**: 대괄호의 불리언 조건(`[guard]`). 참이어야 전이가 발생합니다. 예: `[payment approved]`, `[stock reserved]`.
- **동작**: 전이 중 수행하며 슬래시(`/action`) 뒤에 씁니다. 예: `/charge card`, `/send receipt`.

표준 전이 표기는 다음과 같습니다.

```text
event [guard condition] / action
```
가드와 동작은 선택 사항이며 테스트 목표에 가치가 없거나 존재하지 않으면 생략합니다. 전이는 시작 상태에서 대상 상태로 순간적으로 바뀌는 것으로 모델링합니다.

### 주문 수명 주기 대화형 살펴보기

주문이 `Draft`에서 `Paid`, `Shipped`, `Delivered`로 이동하는 유효 경로를 따라가며 각 이벤트와 상태를 연결합니다. 취소는 허용된 상태에서만 성공해야 하며 배송 이후에는 거부되어야 합니다. 이 흐름을 상태 다이어그램과 표로 나란히 확인하면 빠진 전이와 금지 전이를 구별할 수 있습니다.

```oca-walkthrough
{
  "id": "ctfl-l-4-2c-state-flow",
  "mode": "flow",
  "platform": "주문 수명 주기 상태 머신",
  "title": "전자상거래 주문의 유효 상태와 전이",
  "caption": "이벤트, 가드, 동작에 따라 주문이 Draft에서 Delivered 또는 Cancelled로 이동하는 과정을 따라가세요.",
  "trademark": "ISTQB는 International Software Testing Qualifications Board의 등록 상표입니다. OpenCert Academy는 독립 기관이며 ISTQB와 제휴하거나 ISTQB의 보증을 받지 않습니다.",
  "nodes": [
    {"id": "draft", "label": "Draft", "sub": "장바구니 생성"},
    {"id": "paid", "label": "Paid", "sub": "결제 승인"},
    {"id": "shipped", "label": "Shipped", "sub": "배송사 인계"},
    {"id": "delivered", "label": "Delivered", "sub": "수령 확인"},
    {"id": "cancelled", "label": "Cancelled", "sub": "주문 종료"}
  ],
  "steps": [
    {"label": "Draft -> Paid", "note": "이벤트: submit_payment [card approved] / capture_funds. 주문을 Draft에서 Paid로 이동하고 항목 가격을 고정합니다.", "activeNodes": ["draft", "paid"]},
    {"label": "Paid -> Shipped", "note": "이벤트: dispatch [inventory picked] / notify_carrier. 배송이 시작되면 고객의 일반 취소는 더 이상 허용되지 않습니다.", "activeNodes": ["paid", "shipped"]},
    {"label": "Shipped -> Delivered", "note": "이벤트: confirm_delivery / close_invoice. 정상적인 주문 이행 수명 주기를 완료합니다.", "activeNodes": ["shipped", "delivered"]},
    {"label": "Draft -> Cancelled", "note": "이벤트: cancel / release_cart. 포기했거나 철회한 미결제 초안을 환불 없이 종료합니다.", "activeNodes": ["draft", "cancelled"]},
    {"label": "Paid -> Cancelled", "note": "이벤트: cancel [before pickup] / issue_refund. 배송 전에 실행하면 결제를 취소하고 재고를 복구합니다.", "activeNodes": ["paid", "cancelled"]}
  ]
}
```

## 상태 다이어그램과 상태 테이블

**상태 다이어그램**은 이해관계자에게 유효한 경로를 빠르게 보여줍니다. 다이어그램의 사각지대는 그리지 않은 전이입니다. 금지된 전이는 화살표로 나타나지 않으므로 놓치기 쉽습니다.

**상태 테이블**은 같은 정보를 표로 나타냅니다. 행은 현재 상태, 열은 이벤트를 나타내며 필요한 경우 가드 조건별로 열을 나눕니다. 셀에는 대상 상태와 동작을 기록합니다. 빈 셀은 거부하거나 안전하게 무시해야 하는 무효 전이를 명시적으로 드러냅니다.

| 현재 상태 \ 이벤트 | `submit_payment` | `dispatch` | `confirm_delivery` | `cancel` |
|---|---|---|---|---|
| **Draft** | Paid / `capture_funds` | *(무효)* | *(무효)* | Cancelled / `release_cart` |
| **Paid** | *(무효)* | Shipped / `notify_carrier` | *(무효)* | Cancelled / `issue_refund` |
| **Shipped** | *(무효)* | *(무효)* | Delivered / `close_invoice` | *(무효)* |
| **Delivered** | *(무효)* | *(무효)* | *(무효)* | *(무효)* |
| **Cancelled** | *(무효)* | *(무효)* | *(무효)* | *(무효)* |

상태 테이블에서 항목 수를 빠르게 확인할 수 있습니다.

- **전체 상태**: `5`개(`Draft`, `Paid`, `Shipped`, `Delivered`, `Cancelled`)입니다.
- **유효 전이**: 값이 채워진 셀 `5`개입니다(`Draft->Paid`, `Draft->Cancelled`, `Paid->Shipped`, `Paid->Cancelled`, `Shipped->Delivered`).
- **무효 전이**: 빈 셀 `15`개입니다. 전체 셀 `5 * 4 = 20`개에서 유효한 셀 `5`개를 뺍니다.

상태 모델에서 도출한 테스트 케이스는 보통 초기 상태에서 시작하는 **이벤트 시퀀스**로 작성하고 각 단계의 결과 상태와 동작을 확인합니다. 한 테스트 케이스가 여러 전이를 연속해서 실행할 수 있습니다. 예를 들어 `Draft -> Paid -> Shipped -> Delivered`는 하나의 종단 간 흐름에서 유효 전이 3개를 다룹니다.

:::warning 테스트 케이스마다 무효 전이는 하나만 테스트하세요
무효 전이를 확인할 때는 각 테스트 케이스에서 무효 이벤트를 **한 번만** 시도합니다. 무효 시도 두 개를 연달아 실행하면 첫 시도에서 충돌이 발생하거나 주문이 손상된 상태가 되어 두 번째 검증이 작동하는지 알기 어려울 수 있습니다. 무효 전이를 따로 검사하면 한 결함이 다른 결함을 가리는 **결함 마스킹**을 막을 수 있습니다.
:::

## 커버리지 기준 비교

CTFL v4.0은 약한 기준부터 강한 기준 순서로 세 가지 공식 커버리지 기준을 다룹니다.

| 커버리지 기준 | 커버리지 항목 | 공식 | 강도 및 일반적인 용도 |
|---|---|---|---|
| **모든 상태 커버리지** | 서로 다른 모든 상태 | `(States visited / Total states) * 100` | **가장 약함**: 유효 화살표를 건너뛰고도 모든 상태를 방문할 수 있음 |
| **유효 전이 커버리지** *(0-switch)* | 각 유효 전이 | `(Valid transitions exercised / Total valid transitions) * 100` | **가장 널리 사용**: 모든 상태 커버리지 100%를 보장 |
| **모든 전이 커버리지** | 상태 테이블의 모든 셀(유효 및 무효) | `((Valid + attempted invalid transitions) / Total table cells) * 100` | **세 기준 중 가장 강함**: 모든 상태와 유효 전이를 보장하며 임무 중요 또는 안전 필수 소프트웨어의 기준이 됨 |

### 주문 테이블의 커버리지 계산 예

팀이 `Draft`에서 시작하는 테스트 케이스 두 개를 실행한다고 합시다.

- **TC1**: `submit_payment` -> `dispatch` -> `confirm_delivery`를 실행합니다. `Draft`, `Paid`, `Shipped`, `Delivered`를 방문하고 유효 전이 3개를 다룹니다.
- **TC2**: `cancel`을 실행합니다. `Draft`, `Cancelled`를 방문하고 유효 전이 하나인 `Draft->Cancelled`를 다룹니다.

이제 각 기준을 계산합니다.

1. **모든 상태 커버리지**: `{Draft, Paid, Shipped, Delivered, Cancelled}`를 방문했으므로 `5 / 5 * 100 = 100%`입니다.
2. **유효 전이(0-switch) 커버리지**: 유효 전이 5개 중 4개를 다뤘습니다. `Paid->Cancelled`가 빠져 커버리지는 `4 / 5 * 100 = 80%`입니다.
3. **모든 전이 커버리지**: 유효 전이 4개와 무효 전이 0개를 다뤄 `4 / 20 * 100 = 20%`입니다.

**유효 전이 커버리지를 100%로 높이려면** 누락된 `Paid->Cancelled` 전이를 실행하는 **TC3**를 추가합니다. `submit_payment` 다음 `cancel`을 실행하면 `Draft->Paid->Cancelled`가 됩니다. TC3을 추가하면 유효 전이는 `5 / 5 = 100%`, 전체 전이는 `5 / 20 = 25%`가 됩니다. **모든 전이 커버리지 100%**를 달성하려면 빈 셀 15개도 각각 시도해야 합니다. 보통 무효 셀마다 독립된 부정 테스트 케이스를 두고 오류 메시지를 확인하며 주문이 이전 상태를 유지하는지 검증합니다.

:::predict 0-switch(유효 전이) 커버리지가 모든 상태 커버리지보다 엄격하게 강한 이유는 무엇일까요?
모든 유효 전이는 상태에 들어가거나 상태에서 나옵니다. 연결된 모델에서 유효 전이 커버리지 100%를 달성하려면 모든 화살표를 지나야 하므로 모든 상태를 적어도 한 번 방문하게 됩니다. 반대는 성립하지 않습니다. 위의 TC1과 TC2처럼 상태 5개를 모두 방문해도 중요한 `Paid->Cancelled` 환불 경로는 테스트하지 않을 수 있습니다.
:::

### 0-switch 이후: 1-switch 시퀀스에 대한 짧은 설명

더 넓은 테스트 문헌에서는(CTFL v4.0의 세 가지 핵심 기준을 넘어) **0-switch**를 단일 유효 전이(`A -> B`) 테스트로, **1-switch**를 연속된 유효 전이 쌍(`A -> B -> C`) 테스트로 부릅니다. 1-switch 시퀀스는 주문이 `Draft -> Paid -> Cancelled`로 이동한 뒤 새 결제를 시작할 때 쿠폰 플래그가 지워지지 않는 것과 같은 상태 잔류 결함을 찾습니다. CTFL v4.0 시험에서는 **유효 전이 커버리지가 0-switch 커버리지와 같다**는 점을 알고, 계산은 강의 계획서의 세 기준인 모든 상태, 유효 전이, 모든 전이에 집중하세요.

## 가드에 따라 중복 화살표가 생기는지 확인하는 실무 팁

두 전이가 같은 출발 상태와 이벤트 이름을 공유하면서도 **서로 배타적인 가드 조건**을 가지면(예: `submit_payment [card valid]` -> `Paid` 및 `submit_payment [card declined]` -> `PaymentFailed`), 다이어그램과 상태 테이블에서 **서로 다른 유효 전이 두 개**로 다룹니다. 열 제목을 나누거나 각 가드 조건을 명시해 커버리지를 셀 때 어느 분기도 빠지지 않게 합니다.

:::exam-lens CTFL v4.0 FL-4.2.4 시험 확인 항목
- 표준 표기 **`event [guard] / action`**을 기억하세요.
- **상태 다이어그램**은 무효 전이를 시각적으로 숨기기 쉽습니다. **상태 테이블**은 무효 전이를 빈 셀로 명확히 드러냅니다.
- **결함 마스킹을 피하려면** 테스트 케이스마다 무효 전이를 **하나만** 확인하세요. 무효 점프를 연달아 실행하지 않습니다.
- 기준의 관계를 기억하세요. **모든 전이 100%**는 **유효 전이(0-switch) 100%**를 포함하고, 이는 다시 **모든 상태 100%**를 포함합니다.
- 문제가 초기 상태부터 시작하는 이벤트 시퀀스의 최소 **테스트 케이스 수**를 묻는지, 상태 또는 전이의 **전체 커버리지 항목 수**를 묻는지 확인하세요.
:::

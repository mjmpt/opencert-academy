---
id: ghc-l-5.1b
exam: github-copilot
lang: ko
title: "샘플 데이터 생성 및 레거시 코드 현대화"
summary: GitHub Copilot과 테스트 가드레일을 사용하여 합성 샘플 데이터셋을 안전하게 생성하고 레거시 코드베이스를 점진적으로 현대화하거나 번역합니다.
---

## 시나리오

한 리테일 플랫폼 팀은 유지보수 부담이 큰 두 가지 자산을 운영하고 있습니다. 재고 텍스트 파일을 검증하는 15년 된 Perl CLI 유틸리티와, 매주 진행되는 기능 릴리스를 중단하지 않으면서 TypeScript로 점진적 마이그레이션을 해야 하는 레거시 Python 2/Flask 모놀리스입니다. 동시에 QA 팀은 프로덕션 고객 데이터를 전혀 건드리지 않고도 다국어 주소, 엣지 케이스 날짜, 경계 주문 금액을 포괄하는 현실적인 JSON 및 SQL 시드 데이터셋이 필요합니다. 여러분은 GitHub Copilot으로 샘플 데이터를 생성하고 레거시 시스템을 현대화하는 안전한 워크플로를 구축해야 합니다.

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

## 흔한 실수

- **실제 프로덕션 행을 붙여 넣으며 "이와 같은 샘플 데이터를 더 만들어 줘"라고 요청하기**: 프로덕션 PII나 금융 로그를 채팅에 복사하면 프라이버시 및 규정 준수 위험이 발생하므로 스키마와 합성 제약 조건으로만 프롬프트를 작성해야 합니다.
- **단일 프롬프트나 PR에서 빅뱅 재작성 시도하기**: 거대한 재작성은 아키텍처 변경과 번역 버그가 뒤섞여 사람이 안전하게 리뷰할 수 없게 됩니다.
- **번역과 재설계 혼합하기**: 언어를 번역하는 도중에 비즈니스 로직이나 API 형태를 바꾸면 동등성 테스트가 깨지고 회귀 버그가 숨어듭니다.
- **레거시 번역 중 엣지 케이스 보안 검사 누락하기**: 레거시 스크립트에는 고유한 경로 순회(path-traversal) 방어나 바이너리 검사가 포함된 경우가 많으므로 모든 방어 가드가 번역 후에도 살아 있는지 확인해야 합니다.
- **엔드투엔드 테스트 없이 현대화하기**: 병합을 게이트하는 자동화된 통합 테스트가 없으면 미묘한 동작 편차가 눈에 띄지 않은 채 프로덕션에 도달합니다.

## 시험 핵심 포인트

- 실제 PII를 노출하지 않고 스키마와 경계 제약 조건을 사용하여 **합성 샘플 데이터**를 요청하는 방법을 숙지하십시오.
- **코드 번역** 모범 사례를 이해하십시오(정확한 기능, 오류 의미론, 보안 검사 보존 및 동등성 테스트로 검증).
- GitHub의 점진적 **레거시 현대화** 원칙을 기억하십시오: `REWRITE_PLAN.md`, **"먼저 번역하고 나중에 재설계하기"**, 얇은 래퍼를 동반한 작은 단위별 PR, 자동화된 CI 테스트 및 브랜치 규칙 세트.

## 요약

- 순수 합성 값만을 사용해 스키마와 엣지 케이스 규칙으로부터 직접 테스트 픽스처, JSON 모의 객체, SQL 시드를 생성합니다.
- 엄격한 동작 동등성, 대상 언어 관용구, 나란히 실행하는 자동 검증을 명시하여 독립형 레거시 스크립트를 번역합니다.
- 대규모 레거시 코드베이스는 점진적으로 현대화합니다. 먼저 번역하고 얇은 래퍼 뒤에서 동작을 동일하게 유지하며 모든 PR을 자동화 테스트와 인간 리뷰로 게이트하십시오.

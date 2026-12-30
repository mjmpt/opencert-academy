---
id: ghs-l-4.3
exam: github-advanced-security
lang: ko
title: "코드 스캐닝 결과, 데이터 흐름 경로, 경고 수명 주기 및 Autofix 분석"
summary: "CodeQL 데이터 흐름 경로와 심각도 분류를 해석하고, Pull Request에서 경고 수명 주기 상태 및 해제를 관리하며, Copilot Autofix를 안전하게 적용합니다."
---

:::brief 릴리스 동결 기간 중 Pull Request 분류
한 SaaS 팀이 릴리스 마감 2시간 전에 Node.js 파일 다운로드 엔드포인트를 리팩터링하는 Pull Request를 엽니다. **Code scanning results / CodeQL** 검사에서 High 심각도의 Path Injection 경고(`js/path-injection`)와 Medium 심각도의 ReDoS 경고(`js/polynomial-redos`)가 발생하여 실패합니다. 개발자는 내부 헬퍼가 파일 확장자를 검증하므로 파일 경로가 안전하다고 생각하여 병합 차단을 풀기 위해 경고를 해제(dismiss)하려 합니다. 전체 데이터 흐름 추적과 Autofix 제안을 검토하면 검사가 실제 우회 가능성을 포착한 이유를 확인할 수 있습니다.
:::

## 경고 메타데이터, 심각도 및 category 해석

**Security > Code scanning** 탭(또는 Pull Request 인라인)의 모든 코드 스캐닝 경고는 규칙 메타데이터, 위치 컨텍스트, 심각도 등급을 함께 제공하므로 검토자가 IDE를 열지 않고도 영향을 판단할 수 있습니다.

각 경고는 다음을 표시합니다.

- **규칙 이름 및 ID**: 예를 들어 `Uncontrolled data used in path expression`(`js/path-injection`)이며, `CWE-22` 또는 `CWE-73` 같은 CWE 태그에 연결됩니다.
- **경고 심각도 및 `security-severity` 점수**: CodeQL 보안 쿼리에는 CVSS에서 파생된 숫자 `security-severity` 점수(`0.1`~`10.0`)가 있으며, 이는 **Critical**(`9.0`~`10.0`), **High**(`7.0`~`8.9`), **Medium**(`4.0`~`6.9`), **Low**(`0.1`~`3.9`)에 매핑됩니다. 비보안 코드 품질 쿼리(`security-and-quality` 기반)는 CVSS 보안 심각도 대신 워크플로 문제 수준(**Error**, **Warning**, **Note**)에 매핑됩니다.
- **Category 및 도구**: 경고가 활성화된 브랜치와 함께 어떤 분석기 및 워크플로 `category`(예: `CodeQL /language:javascript-typescript` 또는 `Trivy`)가 결과를 보고했는지 식별합니다.

**코드 스캐닝 보호 규칙 집합(code scanning protection rulesets)** 또는 리포지토리 브랜치 설정이 활성화되어 있으면, 구성된 임계값(예: **Security alerts: High or higher** 또는 **All alerts**)을 충족하는 경고가 발생할 때 Pull Request의 `Code scanning results` 검사가 실패하여 수정되거나 공식적으로 해제될 때까지 병합이 차단됩니다.

## 데이터 흐름 분석 인사이트 추적

오염(taint) 추적 경고에서 CodeQL의 가장 가치 있는 진단 보기는 **Show paths**입니다. CodeQL은 위험한 함수가 실행되는 줄만 표시하는 대신 파일과 헬퍼 함수 전반에 걸친 단계별 **데이터 흐름 그래프**를 렌더링합니다.

1. **소스(Source)**: Express 라우트 핸들러의 `req.query.reportId`처럼 신뢰할 수 없는 입력이 애플리케이션에 유입되는 지점입니다.
2. **중간 단계(전파자, Propagators)**: 오염을 중화하지 않은 채 모듈 간에 전달하는 변수 할당, 객체 속성 래핑, 문자열 보간 또는 헬퍼 반환 값입니다.
3. **싱크(Sink)**: `res.sendFile(fullPath)` 또는 `fs.readFileSync(target)`처럼 오염된 데이터가 악용을 유발하는 민감한 API입니다.

```javascript
// Source: req.query.file (line 14 in routes/export.js)
function buildExportPath(fileName) {
  if (!fileName.endsWith(".csv")) {
    throw new Error("Invalid format");
  }
  // Propagator: path.join resolves "../" segments without confining to baseDir
  return path.join("/srv/exports", fileName);
}

// Sink: res.sendFile receives "../../etc/passwd?.csv" or "../../secrets.csv"
app.get("/download", (req, res) => {
  const safeName = buildExportPath(req.query.file);
  res.sendFile(safeName);
});
```

릴리스 동결 시나리오에서 **Show paths**를 클릭하면 `.endsWith(".csv")` 검사가 경고를 막지 못한 이유가 즉시 드러납니다. 공격자가 `../../config/keys.csv`를 제출하면 확장자 검사를 통과하며, `path.join("/srv/exports", "../../config/keys.csv")`는 `/srv/exports`를 벗어나 `/config/keys.csv`로 이동합니다. CodeQL은 `path.resolve` + `startsWith(baseDir + path.sep)`(또는 `fs.realpathSync` 포함 검사)를 인식된 **정화(sanitizer)** 로직으로 모델링하므로 정규화된 접두사 검사를 추가해야만 오염 경로가 끊어지고 경고가 해결됩니다.

:::exam-lens 분류 시 데이터 흐름 경로 읽기
시험 시나리오에서 개발자가 여러 헬퍼 함수에 걸친 CodeQL 인젝션 또는 탐색 경고가 실제 정탐(true positive)인지 오탐(false positive)인지 확인하는 방법을 묻는 경우, 핵심 기능은 **Show paths**(소스에서 싱크까지의 데이터 흐름 추적)를 검사하는 것입니다. 싱크 줄만 확인하면 업스트림 유효성 검사나 누락된 정화 처리를 놓치게 됩니다.
:::

## 경고 수명 주기, 상태 및 책임 있는 해제

GitHub은 세 가지 수명 주기 상태를 통해 각 코드 스캐닝 경고를 추적합니다.

| 상태 | 경고가 이 상태로 전환되는 방식 | PR 검사 및 재발에 미치는 영향 |
|---|---|---|
| **`open`** | 분석된 브랜치 또는 Pull Request에서 탐지됨 | 심각도가 규칙 집합 임계값과 일치하면 PR 병합 차단 |
| **`fixed`** | 동일한 브랜치/category의 후속 스캔에서 더 이상 경고가 탐지되지 않음(또는 코드가 제거됨) | GitHub에 의해 자동 종료됨; 차단 검사 해제 |
| **`dismissed`** | 권한이 있는 사용자가 문서화된 사유와 함께 수동으로 종료함(또는 위임된 해제 하에 승인됨) | 해당 경고 지문(fingerprint)에 대한 PR 검사 해제; 다시 열지 않는 한 기본 `open` 필터에서 숨겨짐 |

GitHub은 경고를 해제할 때마다 세 가지 해제 사유 중 하나를 선택하도록 요구합니다.

1. **`False positive`**: 경고가 실제 취약점을 나타내지 않습니다(예: 사용자 지정 정화 함수가 싱크 전에 입력을 중화하지만 CodeQL이 아직 해당 사용자 지정 정화 함수를 모델링하지 않은 경우).
2. **`Won't fix` (또는 허용 가능한 위험 / 프로덕션 컨텍스트에서 미사용)**: 동작이 의도적이거나 보완 통제로 완화되었으며 팀이 공식적으로 위험을 수용합니다.
3. **`Used in tests`**: 플래그가 지정된 패턴이 프로덕션에 절대 배포되지 않는 테스트 픽스처, 모의 서버 또는 벤치마크 하네스에만 엄격히 존재합니다.

Pull Request에서 경고를 해제하면 해당 브랜치의 경고 보기 전반에서 억제되며, 리포지토리 또는 조직에서 **위임된 경고 해제(delegated alert dismissal)**가 활성화된 경우 쓰기 권한이 있는 개발자는 PR 검사가 통과되기 전에 Security Manager 또는 지정된 검토자가 승인해야 하는 *해제 요청(dismissal request)*만 제출할 수 있습니다. 나중에 누군가 실수로 경고의 수정 사항을 삭제하거나 `fixed`로 표시된 후 동일한 결함을 다시 유입하면, GitHub은 다음 스캔에서 경고를 **다시 엽니다(reopen)**(또는 지문이 변경된 경우 새 경고를 생성합니다).

:::warning 근본 원인 검증 없는 경고 해제
빨간색 Pull Request 검사를 통과시키기 위해 정탐(true positive)을 `False positive`로 표시하면 근본 취약점이 프로덕션에 남고 기본 `open` Security Overview 대시보드에서 제거됩니다. 항상 데이터 흐름 추적을 검증하고, 정탐은 코드에서 수정하며, `Used in tests` 또는 `Won't fix`로 경고를 해제할 때마다 `dismissed_comment`에 명시적 근거 코멘트를 기록하십시오.
:::

## Copilot Autofix 및 Agentic Autofix로 수정 가속화

CodeQL이 지원되는 언어에서 경고를 발생시키면 **Copilot Autofix**는 CodeQL의 데이터 흐름 컨텍스트와 대규모 언어 모델 추론을 결합하여 Pull Request 대화 또는 경고 보기 내부에 구체적인 수정안을 직접 생성합니다.

각 Autofix 제안에는 다음이 포함됩니다.

- **일반 언어 설명**: 취약점이 악용 가능한 이유와 제안된 코드 편집이 공격 경로를 차단하는 방식을 설명합니다.
- **다중 파일 Diff 미리 보기**: 소스, 중간 헬퍼 또는 헬퍼 라이브러리가 필요한 경우 종속성 임포트(`package.json`, `pom.xml`) 전반에 걸쳐 정확한 줄 편집(예: 문자열 연결을 매개변수화된 SQL 쿼리로 전환하거나 정규화된 `path.resolve` 포함 검사 추가)을 보여 줍니다.
- **원클릭 `Commit suggestion` 또는 `Edit` 제어**: 개발자가 패치를 검토하고 필요시 변수 이름 지정이나 오류 처리를 조정한 뒤 PR 브랜치에 커밋하면, 다음 CodeQL 실행이 경고가 `fixed`로 전환되었는지 검증합니다.

활성 Pull Request 외부의 백로그 수정을 위해 **Agentic Autofix**는 이 워크플로를 확장합니다. 엔지니어 또는 보안 관리자가 하나 이상의 열려 있는 CodeQL 경고(종종 **보안 캠페인(security campaign)** 내에 일괄 포함됨)를 Copilot에 할당하면, Copilot은 리포지토리 컨텍스트를 분석하고 가능한 경우 테스트/빌드를 검증한 뒤 인간 검토를 위해 제안된 수정 사항이 포함된 초안 Pull Request를 엽니다.

:::predict 확인 전 예측: Copilot Autofix가 PR #88에서 `path.resolve` 포함 유효성 검사를 추가하는 커밋을 제안합니다. **Commit suggestion**을 클릭했습니다. 커밋이 반영되는 즉시 CodeQL 경고가 `fixed`로 전환됩니까?
**아니요.** Autofix 패치를 커밋하면 브랜치가 업데이트되고 새 Pull Request 워크플로 실행이 트리거됩니다. 경고는 **CodeQL이 업데이트된 커밋을 다시 스캔 완료**하여 취약점 경로가 사라졌음을 확인한 후에만 `fixed`로 전환되고 Pull Request 검사를 통과시킵니다. 또한 Copilot Autofix는 때때로 미묘한 논리 회귀를 유발하거나 비즈니스 규칙 엣지 케이스를 놓칠 수 있으므로, 개발자는 병합하기 전에 항상 Diff를 검토하고 단위 테스트를 실행해야 합니다.
:::

릴리스 동결 Pull Request로 돌아가면, 엔지니어는 **Show paths**를 검사하여 `path.join`이 여전히 `.csv` 검사를 우회하는 `../` 탐색을 허용함을 확인하고, 성급한 해제를 거부하며, Copilot Autofix의 `path.resolve` 포함 검사를 검토 및 적용한 뒤, 후속 CodeQL 스캔이 `js/path-injection`을 해결됨으로 표시하는 것을 확인하여 릴리스를 깔끔하게 배포합니다.

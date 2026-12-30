---
id: ghs-l-4.1
exam: github-advanced-security
lang: ko
title: "네이티브 CodeQL과 서드파티 SARIF 코드 스캐닝 비교 및 선택"
summary: "GitHub CodeQL 시맨틱 분석과 서드파티 정적 분석 도구를 비교하고, GitHub Code Security 제한 내에서 상호 운용 가능한 SARIF 2.1.0 수집 파이프라인을 설계합니다."
---

:::brief 다중 스캐너 통합 감사
한 핀테크 플랫폼 엔지니어링 팀은 마이크로서비스 모노레포 전반에서 세 가지 보안 도구를 별도로 운영하고 있습니다. Java 및 TypeScript 서비스에는 CodeQL, 컨테이너 및 Terraform 구성 오류 검사에는 Trivy, 내부 사용자 지정 API 가드레일 검사에는 Semgrep을 사용합니다. 개발자들은 외부 CI 로그에 묻힌 탐지 결과를 무시하고 있으며, 보안 검토자는 Pull Request 회귀를 한곳에서 추적할 방법이 없습니다. 세 도구의 출력을 SARIF를 통해 GitHub Code Security로 통합하면 각 분석기의 강점을 유지하면서도 검토자에게 단일화된 통합 경고 피드를 제공할 수 있습니다.
:::

## 네이티브 CodeQL 분석과 서드파티 스캐너

GitHub Code Security는 정적 코드 스캐닝을 위한 두 가지 상호 보완적 모델을 지원합니다. 하나는 **CodeQL** 기반의 네이티브 분석이고, 다른 하나는 Static Analysis Results Interchange Format(**SARIF**)을 통한 **서드파티 정적 분석 도구** 결과 수집입니다. 두 모델 중 어떤 것을 선택할지는 아티팩트 유형, 지원 언어 범위, 분석 깊이, 운영 예산에 따라 달라집니다.

CodeQL은 소스 코드를 데이터로 취급합니다. 정규 표현식으로 원시 텍스트를 스캔하는 대신, 프로그램의 추상 구문 트리(AST), 제어 흐름 그래프, 타입 계층 구조, 데이터 흐름 관계를 포함하는 중간 관계형 **데이터베이스**를 추출합니다. 그런 다음 선언형 **QL** 언어로 작성된 쿼리가 해당 데이터베이스를 탐색하여 신뢰할 수 없는 사용자 입력이 **소스(source)**(예: HTTP 요청 매개변수)에서 함수 경계를 넘어 위험한 **싱크(sink)**(예: SQL 실행 호출 또는 셸 호출)까지 흐르는 경로를 추적합니다. 이러한 시맨틱 접근 방식은 패턴 매칭 린터가 놓치는 다중 파일 인젝션, 함수 간 역직렬화, 경로 탐색 결함을 탐지하며, 경로상의 정화(sanitizer) 로직을 인식하여 잘못된 경고를 억제하므로 오탐(false positive)을 낮게 유지합니다.

서드파티 도구는 CodeQL의 언어 또는 도메인 범위 밖의 공백을 메워 줍니다. Checkov 또는 tfsec 같은 Infrastructure-as-Code(IaC) 스캐너는 Terraform, Bicep, Kubernetes 매니페스트를 평가합니다. Trivy 같은 컨테이너 이미지 스캐너는 OS 패키지와 Dockerfile 지시문을 검사합니다. Semgrep 같은 경량 규칙 엔진은 바이너리를 컴파일하지 않고도 수초 내에 조직 고유의 코딩 규칙을 적용할 수 있습니다. 이러한 도구를 GitHub Actions 또는 외부 CI 러너에서 실행하고 SARIF 출력을 리포지토리의 **Security** 탭에 직접 업로드하여 CodeQL 경고와 함께 관리할 수 있습니다.

| 기능 | 네이티브 CodeQL | 서드파티 SARIF 스캐너 |
|---|---|---|
| **분석 모델** | 시맨틱 관계형 데이터베이스 및 프로시저 간 데이터 흐름 | 공급업체별로 상이(AST 패턴, 정규식, IaC 그래프, 컨테이너 레이어) |
| **지원 대상** | C/C++, C#, Go, Java, Kotlin, JavaScript, TypeScript, Python, Ruby, Swift, GitHub Actions | IaC(Terraform, Kubernetes), 컨테이너, 미지원 언어(PHP, Scala, Elixir) |
| **Autofix 지원** | CodeQL 경고에 대해 Copilot Autofix 및 Agentic Autofix 지원 | GitHub Autofix로 생성되지 않음(서드파티 수정 메타데이터가 있는 경우 해당 데이터에 의존) |
| **설정 경로** | 기본 설정(Default setup, 워크플로 불필요) 또는 고급 설정(Advanced setup, `github/codeql-action`) | Actions 워크플로 또는 `upload-sarif` / REST API를 호출하는 외부 CI |
| **경고 UI 통합** | 전체 데이터 흐름 경로, PR 주석, Security Overview | PR 주석, Security Overview, 경고 수명 주기 추적 |

:::exam-lens GH-500 시험에서의 적절한 분석기 선택
시험 시나리오는 종종 대상 기술과 분석 요구 사항을 함께 제시합니다. 컴파일된 Java 또는 C# 서비스 전반에서 프로시저 간 오염(taint) 추적이 필요하다면 **CodeQL**을 선택합니다. Terraform 플랜, Dockerfile, 또는 PHP 같은 미지원 언어를 스캔하면서 모든 경고를 GitHub Security 탭 내에 통합해 두어야 한다면 **SARIF 2.1.0을 내보내는 서드파티 도구**를 선택합니다.
:::

## SARIF 2.1.0 상호 운용성의 작동 방식

SARIF(Static Analysis Results Interchange Format)는 도구와 플랫폼 간에 정적 분석 결과를 교환하도록 설계된 OASIS 표준 JSON 스키마입니다. GitHub Code Security는 **SARIF 버전 2.1.0** 파일을 수집합니다. 워크플로가 SARIF 문서를 업로드하면 GitHub은 각 실행(run)을 파싱하고 규칙을 등록하며, 파일 위치를 리포지토리 커밋 및 Pull Request Diff에 매핑한 뒤 인라인 Pull Request 코멘트와 함께 경고를 표시합니다.

GitHub 코드 스캐닝용 유효한 SARIF 파일은 `runs` 배열을 중심으로 구성됩니다. 각 run 객체에는 두 가지 핵심 섹션이 포함됩니다.

1. **`tool.driver`**: 스캐너 이름, 시맨틱 버전, `rules` 배열을 식별합니다. 각 규칙은 `id`, `shortDescription`, `fullDescription`, `help`, 그리고 `security-severity`(Critical, High, Medium, Low 심각도 레이블 계산에 사용되는 `0.0`~`10.0` 숫자 점수)와 `tags`(`external/cwe/cwe-089` 같은 CWE 식별자 포함) 등의 `properties`를 정의합니다.
2. **`results`**: `ruleId`, 선택적 `level`(`error`, `warning`, `note`), `message`, `locations`(리포지토리 루트 기준 상대 파일 `uri` 및 `region` 줄/열 번호), 데이터 흐름 단계를 위한 선택적 `codeFlows`, 경고 ID 추적을 위한 `partialFingerprints`를 참조하는 개별 탐지 결과를 나열합니다.

```json
{
  "$schema": "https://json.schemastore.org/sarif-2.1.0.json",
  "version": "2.1.0",
  "runs": [
    {
      "tool": {
        "driver": {
          "name": "InternalPolicyScanner",
          "semanticVersion": "2.4.0",
          "rules": [
            {
              "id": "IAC-014",
              "shortDescription": { "text": "Public S3 bucket ACL configured" },
              "help": { "text": "Set bucket ACL to private and block public access." },
              "properties": {
                "tags": ["security", "external/cwe/cwe-284"],
                "security-severity": "8.2"
              }
            }
          ]
        }
      },
      "results": [
        {
          "ruleId": "IAC-014",
          "level": "error",
          "message": { "text": "Bucket analytics-raw grants public read access." },
          "locations": [
            {
              "physicalLocation": {
                "artifactLocation": { "uri": "infra/storage.tf", "uriBaseId": "%SRCROOT%" },
                "region": { "startLine": 18, "startColumn": 3 }
              }
            }
          ],
          "partialFingerprints": {
            "primaryLocationLineHash": "9e4a1c7f20b3d112:1"
          }
        }
      ]
    }
  ]
}
```

커밋 전반에 걸쳐 경고 안정성을 제어하는 두 가지 필드는 **`partialFingerprints`**와 **`automationDetails.id`**(또는 `github/codeql-action/upload-sarif`의 `category` 입력)입니다. 안정적인 지문(fingerprint)이 없으면 GitHub이 줄 기반 해시를 계산하려 시도하는데, 파일에서 무관한 줄이 이동할 때 중복 경고나 고아 경고가 발생할 수 있습니다. 결정론적 `partialFingerprints` 맵을 제공하면 개발자가 취약한 함수를 20줄 아래로 이동하더라도 GitHub이 기존 열려 있는 경고를 닫고 새 경고를 여는 대신 기존 경고를 업데이트합니다.

마찬가지로 고유한 **`category`**(`run.automationDetails.id`에 매핑됨)를 설정하면 한 도구의 업로드가 같은 커밋에서 다른 스캐너나 다른 구성 요소가 생성한 경고를 덮어쓰는 것을 방지할 수 있습니다. 두 업로드가 동일한 커밋 SHA, ref, category를 공유하면 GitHub은 나중 업로드를 해당 category의 대체본으로 취급하고 누락된 경고를 `fixed`로 표시합니다. 모노레포가 `main`에서 Trivy와 Checkov를 모두 실행한다면 `trivy-container`와 `checkov-terraform`처럼 별도의 category를 할당하여 서로의 결과를 지우지 않도록 해야 합니다.

:::warning Category 충돌로 인한 경고 삭제
리포지토리가 동일한 브랜치에서 고유한 `category` 값(또는 `automationDetails.id` 값) 없이 여러 SARIF 업로드를 실행하면, 각 새 업로드가 기본 category의 이전 분석을 덮어씁니다. 결과적으로 근본적인 결함이 리포지토리에 여전히 남아 있음에도 첫 번째 도구의 경고가 갑자기 `fixed`로 표시됩니다.
:::

## 적용되는 SARIF 업로드 제한 및 잘림 동작

GitHub은 Pull Request 검사의 응답성을 유지하고 스토리지 고갈을 방지하기 위해 SARIF 수집에 엄격한 크기 및 수량 제한을 적용합니다. 노이즈가 많은 서드파티 스캐너를 통합할 때는 어떤 제한이 업로드 거부(hard rejection)를 유발하고 어떤 제한이 자동 잘림(silent truncation)을 유발하는지 정확히 이해해야 합니다.

| SARIF 속성 | 엄격 또는 완화 제한 | 초과 시 동작 |
|---|---|---|
| **Gzip 압축 파일 크기** | 최대 10 MB | Payload Too Large 오류로 업로드 거부 |
| **SARIF 파일당 run 수** | 최대 20개 run | 업로드 거부 |
| **run당 rule 수** | 최대 25,000개 rule | 업로드 거부 |
| **run당 result 수** | 25,000개 허용, 상위 5,000개 저장 | 심각도 우선순위에 따라 상위 5,000개 결과로 잘림 |
| **result당 location 수** | 1,000개 허용, 상위 100개 저장 | 상위 100개 위치로 잘림 |
| **result당 스레드 흐름 위치 수** | 10,000개 허용, 상위 1,000개 저장 | 상위 1,000개 스레드 흐름 위치로 잘림 |

**10 MB gzip 압축 크기**와 **5,000개 저장 결과**의 차이에 유의하십시오. 45 MB짜리 원시 SARIF JSON 파일도 `gzip`으로 압축하면 종종 5 MB 미만으로 줄어들어 전송 제한을 통과하는 반면, 사용자 지정 스크립트를 통한 비압축 업로드는 즉시 실패합니다. 반대로 레거시 코드베이스의 최초 스캔이 단일 run에서 8,400개의 결과를 생성하면 GitHub은 업로드를 수락(최대 25,000개 결과까지 허용)한 뒤 심각도 순으로 정렬된 **상위 5,000개**만 저장하고 워크플로 실행 및 분석 상태에 경고를 표시합니다.

:::predict 확인 전 예측: Checkov 워크플로가 단일 run에 7,200개의 결과가 포함된 4.2 MB gzip 압축 SARIF 파일을 업로드하며, 어떤 결과에도 `security-severity` 속성이 없습니다. 업로드는 실패할까요, 완전히 성공할까요, 아니면 잘린 상태로 성공할까요?
업로드는 **잘린 상태로 성공**합니다. 4.2 MB gzip 크기는 10 MB 엄격 제한 미만이고 7,200개 결과는 run당 25,000개 엄격 제한 미만이므로 GitHub이 페이로드를 수락하고 상위 **5,000개** 결과만 유지한 채 나머지 2,200개 결과는 버립니다. 규칙에 `security-severity` 속성을 추가하면 중요한 탐지 결과가 잘리지 않고 보존되며, 디렉터리 및 category별로 스캔을 분할하면 각 run을 5,000개 미만으로 유지할 수 있습니다.
:::

## GitHub Actions에서 서드파티 SARIF 업로드

GitHub Actions에서는 서드파티 도구가 빌드 단계 중에 `.sarif` 파일을 기록하고 이를 `github/codeql-action/upload-sarif@v3`에 전달합니다. 이 작업에는 `security-events: write` 권한이 필요하며, 코드를 체크아웃하기 위한 `contents: read` 권한과 프라이빗 리포지토리에서 워크플로 아티팩트를 참조할 때 필요한 `actions: read` 권한을 함께 구성합니다.

```yaml
name: Third-party IaC scan
on:
  push:
    branches: [main]
  pull_request:
    branches: [main]

jobs:
  terraform-scan:
    runs-on: ubuntu-latest
    permissions:
      contents: read
      security-events: write
    steps:
      - name: Checkout code
        uses: actions/checkout@v4

      - name: Run Trivy config scan
        uses: aquasecurity/trivy-action@0.28.0
        with:
          scan-type: config
          scan-ref: infra/
          format: sarif
          output: trivy-iac.sarif
        continue-on-error: true

      - name: Upload SARIF results
        uses: github/codeql-action/upload-sarif@v3
        with:
          sarif_file: trivy-iac.sarif
          category: trivy-iac
```

스캐너 단계에 `continue-on-error: true`를 설정하면 `upload-sarif`가 Security 탭에 결과를 게시하기 전에 0이 아닌 종료 코드로 인해 작업이 중단되는 것을 방지합니다. 이후 적용 강제는 개별 YAML 파일의 임시 종료 코드가 아니라 GitHub **코드 스캐닝 보호 규칙 집합(code scanning protection rulesets)**을 통해 중앙에서 제어합니다.

앞서의 핀테크 모노레포 감사 사례로 돌아가면, 플랫폼 팀은 Java 및 TypeScript의 시맨틱 데이터 흐름 분석에는 **CodeQL**을 유지하고, **Trivy**(`category: trivy-iac`)와 **Semgrep**(`category: semgrep-guardrails`)의 결과는 결정론적 `partialFingerprints`를 포함한 SARIF 2.1.0으로 내보내며, 사용자 지정 규칙에 `security-severity` 매핑을 적용하여 모든 경고가 리포지토리 Security 탭과 Security Overview에 일관되게 표시되도록 구성합니다.

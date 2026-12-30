---
exam: github-advanced-security
lang: ko
domain_names:
  ghs-1: "GitHub Security 제품군, 기능 및 에코시스템 설명"
  ghs-2: "Secret Protection(구 secret scanning) 구성 및 사용"
  ghs-3: "공급망 보안(구 Dependabot/Dependency Review) 구성 및 사용"
  ghs-4: "Code Security(구 CodeQL 기반 Code Scanning) 구성 및 사용"
  ghs-5: "보안 운영: 모범 사례, 우선순위 지정 및 해결"
  ghs-6: "GitHub Security 제품군 관리"
level: 중급
summary: "GitHub Advanced Security(GH-500): Secret Protection, push protection, Dependabot 및 Dependency Review를 활용한 공급망 보안, CodeQL 코드 스캐닝, 보안 운영 및 엔터프라이즈 거버넌스를 다룹니다."
audience: "GitHub에서 리포지토리, 파이프라인 및 소프트웨어 공급망을 보호하는 DevSecOps 엔지니어, 보안 관리자 및 개발자를 위한 과정입니다."
goal: "GitHub Secret Protection과 GitHub Code Security를 구성하고, 자격 증명 유출을 방지하며, 종속성 및 CodeQL 경고를 관리하고, 대규모 환경에서 수정 우선순위를 정하며, 조직과 엔터프라이즈 전반의 보안 정책을 거버넌스할 수 있음을 증명합니다."
topics:
  - "GitHub Security 제품군, 라이선스 체계, 보안 SDLC 전략, 경고 수명 주기 및 액세스 거버넌스"
  - "Secret Protection: secret scanning, push protection, 유효성 검사, 위임된 우회, 경로 제외 및 사용자 지정 패턴"
  - "공급망 보안: dependency graph, SBOM 내보내기, Dependabot 경고 및 업데이트, Dependency Review 및 보안 정책"
  - "Code Security: CodeQL 및 타사 SARIF 스캐닝, 워크플로 구성, 트리아지 및 자동화"
  - "보안 운영 및 관리: EPSS 우선순위 지정, 보안 캠페인, Security Overview 및 사용자 지정 보안 구성"
origin: ai-draft
status: draft
sources:
  - url: https://learn.microsoft.com/en-us/credentials/certifications/github-advanced-security/
    title: "GitHub Advanced Security 자격 증명 (Microsoft Learn)"
    checked: 2026-12-30
    expect: ["GitHub Advanced Security"]
  - url: https://learn.microsoft.com/en-us/credentials/certifications/resources/study-guides/gh-500
    title: "GH-500 시험 학습 가이드: GitHub Advanced Security (Microsoft Learn)"
    checked: 2026-12-30
    expect: ["Study guide for Exam GH-500"]
  - url: https://docs.github.com/en/get-started/learning-about-github/about-github-advanced-security
    title: "GitHub Advanced Security 정보 (GitHub Docs)"
    checked: 2026-12-30
    expect: ["GitHub Code Security", "GitHub Secret Protection"]
---
이 과정은 28개 강의를 통해 GitHub Advanced Security 시험(GH-500)의 6개 도메인을 모두 다룹니다. 각 강의는 풀 리퀘스트에서 파트너 토큰이 노출된 상황, 프로덕션 잠금 파일의 전이적 취약점 발견, 수백 개 리포지토리에 걸친 사용자 지정 보안 구성 배포 등 실제 엔지니어링 및 보안 운영 사례에서 출발하여, 이를 해결하는 GitHub UI, YAML 구성 및 CLI 워크플로를 단계별로 설명합니다. 범위가 넓은 목표는 `b` 접미사가 붙은 세부 강의로 나누어 모든 구성 파일, 정규식 규칙 및 거버넌스 정책에 대한 전용 예제와 비교 표를 제공합니다. 연습 문제 은행은 100분 시험과 700/1000 합격 기준 점수에 맞춰 설계된 75개의 시나리오형 연습 문항을 포함합니다. 이 과정은 영어, 스페인어, 브라질 포르투갈어, 한국어 및 일본어로 제공됩니다.

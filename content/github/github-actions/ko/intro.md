---
exam: github-actions
lang: ko
domain_names:
  gha-author: "워크플로 작성 및 관리"
  gha-consume: "워크플로 사용 및 문제 해결"
  gha-actions: "액션 작성 및 유지 관리"
  gha-enterprise: "기업용 GitHub Actions 관리"
  gha-secure: "자동화 보안 및 최적화"
level: 중급
summary: 여러 저장소에서 GitHub Actions 워크플로와 재사용 가능한 액션을 구축하고, 문제를 해결하며, 보안을 강화합니다.
audience: YAML을 읽고 저장소 변경 사항을 검토할 수 있으며 GitHub Actions Certification을 준비하는 관리자와 개발자
goal: 트리거부터 아티팩트까지 실행 과정을 추적하고 공유 러너, 자격 증명 및 릴리스를 보호하는 제어 방법을 선택합니다.
topics:
- 이벤트, 워크플로 구문, 작업 및 재사용 가능한 워크플로
- 실행 로그, 아티팩트 및 문제 해결
- 액션 메타데이터, 입력, 출력 및 버전 관리
- 조직 정책 및 러너 관리
- 토큰 권한, 공급망 제어 및 워크플로 효율성
sources:
- url: https://docs.github.com/en/actions/reference/workflows-and-actions/events-that-trigger-workflows
  title: Events that trigger workflows (GitHub Docs)
  checked: '2026-12-13'
  expect:
  - Workflow triggers are events that cause a workflow to run
- url: https://docs.github.com/en/actions/how-tos/reuse-automations/reuse-workflows
  title: Reuse workflows (GitHub Docs)
  checked: '2026-12-13'
  expect:
  - Learn how to avoid duplication when creating a workflow by reusing existing workflows
---

한 저장소에서는 릴리스 워크플로가 통과하지만 다른 저장소에서는 실패합니다. 두 저장소 모두 같은 액션을 사용합니다. 트리거 이벤트부터 살펴보고, 입력값과 토큰 권한을 비교한 다음, 러너 로그를 확인해 최초 실패 지점을 찾습니다.

워크플로를 작성하고, 누락되거나 실패한 실행을 진단하며, 반복되는 단계를 액션으로 패키징할 시점을 판단합니다. 이 과정에서는 공유 러너 관리, 조직 정책, 빌드 아티팩트 및 릴리스 제어도 다룹니다. 팀 전체에 변경 사항을 적용하기 전에 권한이 제한된 테스트 저장소에서 확인하세요.

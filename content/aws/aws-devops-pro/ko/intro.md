---
exam: aws-devops-pro
lang: ko
domain_names:
  awsdop-1: "SDLC 자동화"
  awsdop-2: "구성 관리 및 IaC"
  awsdop-3: "복원력 있는 클라우드 솔루션"
  awsdop-4: "모니터링 및 로깅"
  awsdop-5: "인시던트 및 이벤트 대응"
  awsdop-6: "보안 및 규정 준수"
level: 프로페셔널
summary: DOP-C02 전체 범위에 걸쳐 안전하고 신뢰할 수 있으며 관찰 가능한 AWS 제공 시스템을 설계하고 운영할 준비를 하세요.
audience: 제공, 인프라, 복원력, 운영, 인시던트 대응 및 보안 전반에서 AWS Certified DevOps Engineer Professional 자격을 준비하는 엔지니어와 관리자.
goal: 소프트웨어 제공, 인프라 자동화, 복원력 있는 시스템, 모니터링, 이벤트 대응 및 보안 거버넌스를 위한 AWS 서비스와 운영 제어를 선택합니다.
topics:
- CI/CD 파이프라인, 자동화된 테스트, 아티팩트 관리 및 배포 전략
- 코드형 인프라, 구성 관리, 계정 거버넌스 및 플릿 자동화
- 고가용성, 확장, 백업, 복구, 모니터링, 로깅 및 문제 해결
- 이벤트 기반 인시던트 대응, 자격 증명 관리, 보안 제어 및 감사 증거
sources:
- url: https://docs.aws.amazon.com/aws-certification/latest/devops-engineer-professional-02/devops-engineer-professional-02-domain1.html
  title: 'Content Domain 1: SDLC Automation'
  checked: '2026-12-13'
  expect:
  - Implement CI/CD pipelines
- url: https://docs.aws.amazon.com/codepipeline/latest/userguide/pipeline-types.html
  title: Pipeline types
  checked: '2026-12-13'
  expect:
  - V2 type pipelines have the same structure as a V1 type
---

릴리스 실패로 인해 한 AWS 리전에서 이전 빌드가 계속 실행됩니다. 먼저 파이프라인을 통해 커밋을 추적하고, 각 계정에 도달한 아티팩트와 배포를 승인한 역할을 확인합니다. 그런 다음 지표, 로그 및 배포 이벤트를 사용해 롤백할지 계속 진행할지 결정합니다.

이 과정은 DOP-C02 도메인 전반에서 이러한 작업을 다룹니다. 배포 전략을 비교하고, 코드형 인프라를 관리하며, 장애에 대비하고 인시던트 대응을 자동화합니다. 각 단계에서 권한과 감사 기록을 검토합니다. 프로덕션 환경에 적용하기 전에 샌드박스에서 변경 사항을 연습합니다.

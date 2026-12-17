---
exam: aws-security-specialty
lang: ko
domain_names:
  awsscs-detect: "탐지"
  awsscs-incident: "인시던트 대응"
  awsscs-infra: "인프라 보안"
  awsscs-iam: "자격 증명 및 액세스 관리"
  awsscs-data: "데이터 보호"
  awsscs-governance: "보안 기초 및 거버넌스"
level: 전문
summary: 탐지, 인시던트 대응, 인프라, 자격 증명, 데이터 보호 및 거버넌스를 위한 AWS 보안 제어를 계획하고 운영합니다.
audience: AWS Certified Security Specialty (SCS-C03) 시험을 준비하는 보안 엔지니어와 클라우드 관리자
goal: 모니터링 및 대응부터 인프라, 자격 증명, 데이터 보호, 거버넌스까지 6개 시험 도메인 전반에서 AWS 보안 제어를 선택하고 구현하며 문제를 해결합니다.
topics:
- 계정 및 리전 전반의 탐지, 로깅, 모니터링 및 경보
- 인시던트 대응 계획 수립, 테스트, 조사, 억제 및 복구
- 엣지 서비스, 컴퓨팅 워크로드 및 네트워크를 위한 인프라 보안
- 인증, 권한 부여, 임시 자격 증명 및 최소 권한
- 암호화, 데이터 무결성, 보존, 백업, 보안 암호 및 키 관리
- 중앙 집중식 계정 거버넌스, 보안 배포 및 규정 준수 평가
sources:
- url: https://docs.aws.amazon.com/aws-certification/latest/security-specialty-03/security-specialty-03-domain1.html
  title: 'Content Domain 1: Detection (AWS)'
  checked: '2026-12-13'
  expect:
  - Design and implement monitoring and alerting solutions
- url: https://docs.aws.amazon.com/guardduty/latest/ug/guardduty_findings_eventbridge.html
  title: Processing GuardDuty findings with Amazon EventBridge
  checked: '2026-12-13'
  expect:
  - GuardDuty automatically publishes (sends) findings as events to Amazon EventBridge
- url: https://docs.aws.amazon.com/aws-certification/latest/security-specialty-03/security-specialty-03-domain2.html
  title: 'Content Domain 2: AWS Certified Security Specialty'
  checked: '2026-12-13'
  expect:
  - Design and test an incident response plan
- url: https://docs.aws.amazon.com/aws-certification/latest/security-specialty-03/security-specialty-03-domain3.html
  title: 'Content Domain 3: AWS Certified Security Specialty'
  checked: '2026-12-13'
  expect:
  - Design, implement, and troubleshoot security controls for network edge services
- url: https://docs.aws.amazon.com/aws-certification/latest/security-specialty-03/security-specialty-03-domain4.html
  title: 'Content Domain 4: AWS Certified Security Specialty'
  checked: '2026-12-13'
  expect:
  - Design, implement, and troubleshoot authentication strategies
- url: https://docs.aws.amazon.com/aws-certification/latest/security-specialty-03/security-specialty-03-domain5.html
  title: 'Content Domain 5: AWS Certified Security Specialty'
  checked: '2026-12-13'
  expect:
  - Design and implement controls for data in transit
- url: https://docs.aws.amazon.com/aws-certification/latest/security-specialty-03/security-specialty-03-domain6.html
  title: 'Content Domain 6: AWS Certified Security Specialty'
  checked: '2026-12-13'
  expect:
  - Develop a strategy to centrally deploy and manage AWS accounts
---

이 과정은 AWS Certified Security Specialty SCS-C03의 전체 시험 범위를 따릅니다. 탐지 및 로깅, 인시던트 대응, 인프라 보안, 자격 증명 및 액세스 관리, 데이터 보호, 보안 기반 및 거버넌스를 다룹니다. 강의에서는 공식 시험 과제를 원격 측정 데이터 검증, 영향을 받은 워크로드 격리, 액세스 제어 선택, 키와 보안 암호 보호, 리소스 규정 준수 평가와 같은 운영상의 의사 결정과 연결합니다.

연습 문제를 통해 계정, 워크로드 및 인시던트 시나리오에 이러한 의사 결정을 적용해 보세요. 서비스 동작 및 제한 사항은 인용된 AWS 문서를 검토하고, 프로덕션에 적용하기 전에 비프로덕션 환경에서 변경 사항을 검증하세요.

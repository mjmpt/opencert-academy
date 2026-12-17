---
exam: aws-security-specialty
lang: pt-br
domain_names:
  awsscs-detect: "Detecção"
  awsscs-incident: "Resposta a incidentes"
  awsscs-infra: "Segurança da infraestrutura"
  awsscs-iam: "Gerenciamento de identidade e acesso"
  awsscs-data: "Proteção de dados"
  awsscs-governance: "Fundamentos de segurança e governança"
level: Especialidade
summary: Planeje e opere controles de segurança da AWS para detecção, resposta a incidentes, infraestrutura, identidade, proteção
  de dados e governança.
audience: Engenheiros de segurança e administradores de nuvem que estão se preparando para a certificação AWS Certified Security
  Specialty (SCS-C03).
goal: Selecione, implemente e solucione problemas de controles de segurança da AWS nos seis domínios do exame, do monitoramento
  e resposta à infraestrutura, identidade, proteção de dados e governança.
topics:
- Detecção, registro em logs, monitoramento e alertas entre contas e regiões
- Planejamento, teste, investigação, contenção e recuperação de resposta a incidentes
- Segurança da infraestrutura para serviços de borda, cargas de trabalho de computação e redes
- Autenticação, autorização, credenciais temporárias e privilégio mínimo
- Criptografia, integridade de dados, retenção, backup, segredos e gerenciamento de chaves
- Governança centralizada de contas, implantação segura e avaliação de conformidade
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

O curso segue o programa completo da certificação AWS Certified Security Specialty SCS-C03. Ele abrange detecção e registro em logs, resposta a incidentes, segurança da infraestrutura, gerenciamento de identidade e acesso, proteção de dados e fundamentos de segurança e governança. As aulas relacionam as tarefas oficiais a decisões operacionais, como validar telemetria, conter uma carga de trabalho afetada, selecionar controles de acesso, proteger chaves e segredos e avaliar a conformidade dos recursos.

Use as questões práticas para aplicar essas decisões a cenários envolvendo contas, cargas de trabalho e incidentes. Consulte a documentação da AWS citada para verificar o comportamento e os limites dos serviços e valide as alterações em um ambiente de não produção antes de aplicá-las à produção.

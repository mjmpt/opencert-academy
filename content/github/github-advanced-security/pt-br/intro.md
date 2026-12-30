---
exam: github-advanced-security
lang: pt-br
domain_names:
  ghs-1: "Descrever suítes, recursos e ecossistema do GitHub Security"
  ghs-2: "Configurar e usar o Secret Protection (antigo secret scanning)"
  ghs-3: "Configurar e usar a segurança da cadeia de suprimentos (antigo Dependabot/Dependency Review)"
  ghs-4: "Configurar e usar o Code Security (antigo Code Scanning com CodeQL)"
  ghs-5: "Operações de segurança: melhores práticas, priorização e remediação"
  ghs-6: "Administração das suítes do GitHub Security"
level: Associado
summary: "GitHub Advanced Security (GH-500): Secret Protection, push protection, segurança da cadeia de suprimentos com Dependabot e Dependency Review, varredura de código com CodeQL, operações de segurança e governança corporativa."
audience: "Para engenheiros de DevSecOps, administradores de segurança e desenvolvedores que protegem repositórios, pipelines e cadeias de suprimentos de software no GitHub."
goal: "Demonstrar que você sabe configurar o GitHub Secret Protection e o GitHub Code Security, evitar vazamentos de credenciais, gerenciar alertas de dependências e do CodeQL, priorizar remediações em escala e governar políticas de segurança em organizações e empresas."
topics:
  - "Suítes do GitHub Security, licenciamento, estratégias de SDLC seguro, ciclo de vida de alertas e governança de acesso"
  - "Secret Protection: secret scanning, push protection, verificações de validade, delegated bypass, exclusões e padrões personalizados"
  - "Segurança da cadeia de suprimentos: dependency graph, exportações SBOM, alertas e atualizações do Dependabot, Dependency Review e políticas de segurança"
  - "Code Security: varredura com CodeQL e arquivos SARIF de terceiros, configuração de workflows, triagem e automação"
  - "Operações e administração de segurança: priorização com EPSS, Security campaigns, Security Overview e configurações de segurança personalizadas"
origin: ai-draft
status: draft
sources:
  - url: https://learn.microsoft.com/en-us/credentials/certifications/github-advanced-security/
    title: "Certificações GitHub Advanced Security (Microsoft Learn)"
    checked: 2026-12-30
    expect: ["GitHub Advanced Security"]
  - url: https://learn.microsoft.com/en-us/credentials/certifications/resources/study-guides/gh-500
    title: "Guia de estudo para a prova GH-500: GitHub Advanced Security (Microsoft Learn)"
    checked: 2026-12-30
    expect: ["Study guide for Exam GH-500"]
  - url: https://docs.github.com/en/get-started/learning-about-github/about-github-advanced-security
    title: "Sobre o GitHub Advanced Security (GitHub Docs)"
    checked: 2026-12-30
    expect: ["GitHub Code Security", "GitHub Secret Protection"]
---
Este curso cobre todos os seis domínios da prova GitHub Advanced Security (GH-500) em 28 aulas. Cada aula parte de um incidente realista de engenharia ou operações de segurança, como um token de parceiro exposto em um pull request, uma vulnerabilidade transitiva em um lockfile de produção ou a implantação de uma configuração de segurança personalizada em centenas de repositórios, e percorre a interface do GitHub, configurações YAML e fluxos na CLI que resolvem o problema. Objetivos amplos são divididos em sub-aulas focadas, marcadas com o sufixo `b`, para que cada arquivo de configuração, regra regex e política de governança receba exemplos dedicados e tabelas comparativas. O banco de prática conta com 75 questões baseadas em cenários modeladas na prova de 100 minutos, com pontuação de aprovação em escala de 700/1000. Este curso está disponível em inglês, espanhol, português brasileiro, coreano e japonês.

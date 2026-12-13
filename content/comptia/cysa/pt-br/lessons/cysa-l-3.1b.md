---
id: cysa-l-3.1b
exam: cysa
lang: pt-br
title: 'Aplicação de frameworks: defesa orientada por ameaças, purple teaming e cobertura de detecção'
summary: 'Como analistas usam ATT&CK e outros frameworks no dia a dia: perfil de ameaça, mapeamento de detecções, exercícios purple team, testes com metodologias abertas e relatórios de cobertura.'
---

## Cenário

Após o incidente de phishing, o CISO da seguradora financia um pequeno programa de “defesa orientada por ameaças”. O líder do SOC precisa decidir quais técnicas de ataque importam mais para a empresa, verificar se as ferramentas atuais as detectariam e realizar o primeiro exercício purple team com a equipe red interna em seis semanas. O conselho quer um resumo de progresso de uma página a cada trimestre.

## O que você precisa saber

### Defesa orientada por ameaças

Defesa orientada por ameaças significa escolher atividades de segurança conforme a forma como adversários reais atacam organizações semelhantes. Etapas:

1. **Crie um perfil de ameaça:** quais grupos adversários e ecossistemas criminosos atacam o setor, a região e as tecnologias usadas? Consulte relatórios ISAC, relatórios de ameaças de fabricantes, avisos governamentais e incidentes próprios.
2. **Extraia técnicas:** liste técnicas ATT&CK usadas pelos adversários, como T1566 Phishing, T1059.001 PowerShell, T1003 OS Credential Dumping e T1486 Data Encrypted for Impact.
3. **Avalie a cobertura:** para cada técnica, registre controles preventivos, regras de detecção, fontes de dados disponíveis e playbooks de resposta.
4. **Priorize lacunas:** corrija primeiro técnicas prováveis e pouco cobertas.
5. **Valide:** teste por emulação, não por suposição.

### Fontes de dados e detecções

ATT&CK lista **fontes de dados** e **componentes de dados** para cada técnica, como criação de processos, execução de comandos, conteúdo do tráfego de rede e logs de autenticação. Antes de escrever uma regra, confirme que os dados existem no SIEM com detalhes suficientes. Muitas lacunas de cobertura são lacunas de dados: registro de blocos de script PowerShell desativado, ausência de logs DNS ou falta de coleta de logs de auditoria da nuvem.

### Purple teaming

Equipes **red** emulam adversários; equipes **blue** defendem. Em exercícios **purple team**, trabalham juntas: a equipe red executa uma técnica, a equipe blue verifica se ela foi impedida, registrada, detectada e respondida, e as duas ajustam os controles no momento. Benefícios: melhoria mais rápida, compreensão compartilhada e evidências para alegações de cobertura.

**Planos de emulação de adversários** descrevem sequências realistas de técnicas de um grupo específico. Exercícios pequenos e focados, de cinco a dez técnicas, são mais fáceis de executar e analisar que uma campanha inteira.

### Metodologias de teste

| Metodologia | Foco |
|---|---|
| OSSTMM | Teste estruturado de segurança operacional com métricas definidas |
| OWASP Web Security Testing Guide e Top 10 | Teste de aplicações web e riscos comuns |
| Padrões de teste de penetração (escopo e regras de engajamento) | Testes autorizados com limites claros |
| Emulação baseada em ATT&CK | Testes de comportamento, detecção e resposta |

Todo teste exige **autorização por escrito**, escopo, horário e regras de engajamento, especialmente em produção.

### Relatórios de cobertura

Use categorias simples para cada técnica: **sem cobertura**, **somente registrada**, **detectada**, **impedida**. Evite mapas de calor que pareçam completos, mas se baseiem em suposições não testadas. Acompanhe mudanças no tempo e vincule cada melhoria a um chamado ou registro de mudança.

### Escolha do que emular

Nem toda técnica é igualmente útil para testar. Prefira técnicas presentes em vários relatórios recentes do seu setor, com alto impacto potencial (roubo de credenciais, movimentação lateral e criptografia de dados) e que suas ferramentas dizem detectar, mas nunca foram testadas. Inclua ao menos uma técnica que você espera não detectar. Demonstrar uma lacuna vale tanto quanto comprovar uma detecção, pois justifica claramente um investimento. Registre cada teste com comando ou ferramenta exatos, horário, host e o que a equipe blue observou, para que os resultados possam ser repetidos após mudanças.

### Trabalho com a liderança

A liderança não precisa de IDs de técnicas. Explique os resultados em termos de negócio: “Agora detectamos em cinco minutos o método usado na maioria dos ataques de ransomware do nosso setor. No trimestre passado, ele passava despercebido.” Relacione cada lacuna ao risco para o negócio e ao custo ou esforço para resolvê-la.

## Como funciona na prática

```text
Week 1: Threat profile
  - Sector reports: ransomware affiliates, business email compromise, credential theft
  - Top 15 techniques selected, e.g. T1566, T1059.001, T1003.001, T1021.001 (RDP),
    T1047 (WMI), T1486, T1567 (exfil to cloud storage)
Week 2-3: Coverage review
  - T1003.001 LSASS dumping: EDR alert exists (detected)
  - T1047 WMI remote execution: logged in EDR but no rule (logged only)
  - T1567 exfiltration to cloud storage: no proxy content inspection (not covered)
Week 4-5: Purple team exercise (authorized, test hosts, business hours)
  - Red runs 8 techniques; blue watches SIEM and EDR live
  - Results: 5 detected, 2 logged only, 1 missed; 3 new rules written and tested same day
Week 6: Report
  - One page: techniques tested, before/after status, next quarter's priorities
```

Ideia de detecção para T1047, criada após o exercício:

```text
Rule: Remote WMI process creation
Logic: process_creation where parent = "WmiPrvSE.exe"
       and child in ("powershell.exe","cmd.exe") and logon_type = network
Tuning: exclude known management servers; review weekly false positives
```

### Continuidade

Repita os exercícios trimestralmente, alternando as técnicas e testando novamente as antigas após mudanças importantes, como uma nova versão do EDR ou migração de SIEM. Atualize o perfil de ameaças com incidentes reais. Com o tempo, o programa se torna um histórico mensurável de melhorias em detecção, não um projeto isolado.

### Relação com resposta a incidentes

Frameworks também ajudam durante incidentes em andamento. Quando um alerta é disparado para uma técnica, a matriz ATT&CK indica ações que o adversário pode realizar em seguida, como movimentação lateral por RDP ou SMB após roubar credenciais. Isso permite buscar esses comportamentos imediatamente, em vez de aguardar outro alerta. Playbooks podem citar IDs de técnicas para que os responsáveis encontrem as etapas corretas.

Guarde os resultados dos exercícios em um rastreador compartilhado junto ao mapa de cobertura. Cada linha lista técnica, data do teste, resultado (impedida, detectada, somente registrada, não detectada), regra ou controle envolvido e chamado de acompanhamento. Após um ano, esse rastreador é uma evidência robusta para auditorias e seguradoras de que as detecções foram testadas, não presumidas.

Compartilhe um resumo do rastreador com a equipe red para que o exercício seguinte use os aprendizados.

## Erros comuns

- **Criar mapas de cobertura com base em alegações do fabricante**, sem testes.
- **Escrever regras sem coletar a fonte de dados necessária.**
- **Testar em produção sem autorização** ou regras de engajamento.
- **Fazer exercícios enormes sem acompanhamento.** Exercícios pequenos, frequentes e registrados funcionam melhor.
- **Ignorar falsos positivos**, que reduzem a confiança nas novas detecções.

## Foco do exame

- Explique defesa orientada por ameaças e como ATT&CK a apoia.
- Descreva exercícios purple team e emulação de adversários.
- Reconheça metodologias como OSSTMM e guias OWASP e a necessidade de autorização.
- Relate cobertura de detecção com honestidade e use-a para priorizar o trabalho.

## Resumo

- Comece pelos adversários mais propensos a atacar a organização.
- Relacione as técnicas deles à prevenção, registro e detecção.
- Valide por exercícios purple team, não por suposições.
- As fontes de dados precisam existir para que as detecções funcionem.
- Relate a cobertura de forma simples e acompanhe-a ao longo do tempo.

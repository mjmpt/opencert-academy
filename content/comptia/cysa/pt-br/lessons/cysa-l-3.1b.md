---
id: cysa-l-3.1b
exam: cysa
exam_version: V4 (CS0-004), launched 2026-06-23
objective_ids:
- cysa-3.1
lang: pt-br
title: 'Aplicação de frameworks: defesa orientada por ameaças, purple teaming e cobertura de detecção'
summary: 'Como analistas usam ATT&CK e outros frameworks no dia a dia: perfil de ameaça, mapeamento de detecções, exercícios purple team, testes
  com metodologias abertas e relatórios de cobertura.'
origin: ai-draft
sources:
- url: https://attack.mitre.org/
  title: MITRE ATT&CK
  checked: 2026-11-24
  expect:
  - tactics
- url: https://csrc.nist.gov/pubs/sp/800/61/r3/final
  title: SP 800-61 Rev. 3, Incident Response Recommendations and Considerations for Cybersecurity Risk Management (NIST)
  checked: 2026-11-24
  expect:
  - incident response
- url: https://owasp.org/www-project-top-ten/
  title: OWASP Top 10
  checked: 2026-11-24
  expect:
  - web application security risks
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
---

:::brief Cenário
Após o incidente de phishing, o CISO da seguradora financia um pequeno programa de “defesa orientada por ameaças”. O líder do SOC precisa decidir quais técnicas de ataque importam mais para a empresa, verificar se as ferramentas atuais as detectariam e realizar o primeiro exercício purple team com a equipe red interna em seis semanas. O conselho quer um resumo de progresso de uma página a cada trimestre.
:::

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
Semana 1: perfil de ameaças
  - Relatórios do setor: afiliados de ransomware, comprometimento de e-mail corporativo, roubo de credenciais
  - Selecionadas as 15 principais técnicas, por exemplo T1566, T1059.001, T1003.001, T1021.001 (RDP),
    T1047 (WMI), T1486, T1567 (exfiltração para armazenamento em nuvem)
Semana 2-3: revisão de cobertura
  - T1003.001 despejo de LSASS: existe alerta de EDR (detectado)
  - T1047 execução remota por WMI: registrado no EDR, mas sem regra (somente registrado)
  - T1567 exfiltração para armazenamento em nuvem: sem inspeção do conteúdo do proxy (sem cobertura)
Semana 4-5: exercício de equipe roxa (autorizado, hosts de teste, horário comercial)
  - Equipe vermelha executa 8 técnicas; equipe azul monitora SIEM e EDR ao vivo
  - Resultados: 5 detectadas, 2 somente registradas, 1 não detectada; 3 regras novas escritas e testadas no mesmo dia
Semana 6: relatório
  - Uma página: técnicas testadas, estado antes/depois, prioridades do próximo trimestre
```

Ideia de detecção para T1047, criada após o exercício:

```text
Regra: criação de processo remoto por WMI
Lógica: process_creation onde parent = "WmiPrvSE.exe"
       e child in ("powershell.exe","cmd.exe") e logon_type = network
Ajuste: excluir servidores de gerenciamento conhecidos; revisar semanalmente falsos positivos
```

### Continuidade

Repita os exercícios trimestralmente, alternando as técnicas e testando novamente as antigas após mudanças importantes, como uma nova versão do EDR ou migração de SIEM. Atualize o perfil de ameaças com incidentes reais. Com o tempo, o programa se torna um histórico mensurável de melhorias em detecção, não um projeto isolado.

### Relação com resposta a incidentes

Frameworks também ajudam durante incidentes em andamento. Quando um alerta é disparado para uma técnica, a matriz ATT&CK indica ações que o adversário pode realizar em seguida, como movimentação lateral por RDP ou SMB após roubar credenciais. Isso permite buscar esses comportamentos imediatamente, em vez de aguardar outro alerta. Playbooks podem citar IDs de técnicas para que os responsáveis encontrem as etapas corretas.

Guarde os resultados dos exercícios em um rastreador compartilhado junto ao mapa de cobertura. Cada linha lista técnica, data do teste, resultado (impedida, detectada, somente registrada, não detectada), regra ou controle envolvido e chamado de acompanhamento. Após um ano, esse rastreador é uma evidência robusta para auditorias e seguradoras de que as detecções foram testadas, não presumidas.

Compartilhe um resumo do rastreador com a equipe red para que o exercício seguinte use os aprendizados.

:::predict O mapa de cobertura do SOC marca uma técnica como “detectada”, mas a fonte de logs parou de encaminhar eventos durante o teste do mês passado. O CISO pode informar que a cobertura foi validada?
Não. Marque o estado como não verificado ou sem cobertura atual, restaure a fonte de dados e repita um teste autorizado com o evento esperado registrado. Capture se o controle preveniu, registrou, detectou e apoiou a resposta. Uma capacidade anunciada pelo fornecedor ou um teste antigo bem-sucedido não comprova cobertura atual quando falta a telemetria necessária.
:::
```oca-lab
{
  "id": "cysa-31b-coverage-branch-v1",
  "type": "branch",
  "title": "Valide uma alegação de cobertura de detecção",
  "start": "telemetry",
  "nodes": {
    "telemetry": {
      "prompt": "Uma técnica está marcada como detectada, mas os eventos de endpoint necessários não chegaram ao SIEM durante a revisão mais recente. O que o responsável pela cobertura deve fazer?",
      "choices": [
        {
          "label": "Mantenha o estado detectado porque a regra do SIEM está habilitada",
          "verdict": "avoid",
          "outcome": "O mapa exagera a cobertura operacional.",
          "explain": "Uma regra habilitada sem eventos de entrada não demonstra detecção."
        },
        {
          "label": "Marque a alegação como não verificada e restaure a coleta de eventos",
          "verdict": "best",
          "outcome": "O mapa reflete a lacuna real de evidências.",
          "explain": "Não é possível validar uma detecção quando falta a telemetria necessária.",
          "next": "exercise"
        }
      ]
    },
    "exercise": {
      "prompt": "O encaminhamento de eventos foi restaurado em um ambiente de teste. Quais evidências a equipe purple deve registrar durante a verificação autorizada?",
      "choices": [
        {
          "label": "Evento esperado, alerta observado, tempo de resposta e responsável pelo acompanhamento",
          "verdict": "best",
          "outcome": "O resultado pode ser repetido e relacionado a uma melhoria específica.",
          "explain": "Evidências e responsabilidades sustentam um estado de cobertura e uma próxima ação defensáveis."
        },
        {
          "label": "Apenas que a ferramenta de teste terminou sem erro",
          "verdict": "avoid",
          "outcome": "Não há prova de que a telemetria, a detecção ou a resposta funcionaram.",
          "explain": "A conclusão da ferramenta não mostra o que a equipe blue recebeu ou fez."
        }
      ]
    }
  }
}
```

### Exemplo resolvido: tornar uma alegação de cobertura testável

O SOC da seguradora planeja um pequeno exercício purple team em torno de um comportamento identificado no perfil de ameaças. Antes do exercício, o engenheiro de detecção confirma qual componente de dados a análise proposta exige, se o endpoint e o SIEM estão configurados para coletá-lo e qual equipe pode ver o evento resultante. O responsável pelo exercício registra os hosts autorizados, a janela de tempo, os critérios de sucesso e as condições de interrupção. Assim, “temos uma regra” se transforma em uma pergunta que pode ser respondida com resultados observáveis.

Durante a verificação, a equipe red executa somente a etapa de emulação aprovada no host de teste designado. A equipe blue registra o evento do endpoint, o horário de ingestão pelo SIEM, o horário do alerta e a ação do analista. Se o endpoint bloquear o comportamento, o resultado é prevenção. Se permitir o comportamento, mas gerar um alerta útil, o resultado pode contar como detecção. Se houver evento sem alerta, ele foi apenas registrado. Se os dados necessários nunca chegarem, o teste revela uma lacuna de coleta. A equipe deve preservar essas distinções no mapa de cobertura.

O engenheiro de detecção verifica então se o alerta contém contexto suficiente para apoiar uma resposta. Uma notificação que cita um host, mas omite o usuário, a relação entre processos ou o horário, pode ser difícil de tratar. O SOC registra os campos ausentes e designa um responsável para aprimorar a coleta ou a lógica da regra. Após a alteração, a equipe repete a mesma verificação autorizada em condições comparáveis. Também registra falsos positivos e qualquer impacto na administração rotineira para que o ajuste não suprima sinais úteis sem aviso.

O rastreador do exercício relaciona a técnica, a data do teste, o escopo, a fonte de dados, o comportamento esperado, o resultado observado, a ação do analista e o chamado de acompanhamento. O relatório trimestral resume a cobertura validada e as lacunas pendentes em termos simples de negócio. Ele não declara cobertura de uma técnica inteira porque um único teste restrito foi bem-sucedido. A cobertura se aplica somente ao comportamento, caminho de dados e ambiente testados. Se o SIEM migrar ou o registro de endpoint mudar, o responsável agenda nova validação. Essa disciplina mantém o mapa atualizado e oferece à liderança uma visão honesta da capacidade defensiva.

:::warning Erros comuns
- **Criar mapas de cobertura com base em alegações do fabricante**, sem testes.
- **Escrever regras sem coletar a fonte de dados necessária.**
- **Testar em produção sem autorização** ou regras de engajamento.
- **Fazer exercícios enormes sem acompanhamento.** Exercícios pequenos, frequentes e registrados funcionam melhor.
- **Ignorar falsos positivos**, que reduzem a confiança nas novas detecções.
:::

:::exam-lens Foco do exame
- Explique defesa orientada por ameaças e como ATT&CK a apoia.
- Descreva exercícios purple team e emulação de adversários.
- Reconheça metodologias como OSSTMM e guias OWASP e a necessidade de autorização.
- Relate cobertura de detecção com honestidade e use-a para priorizar o trabalho.
:::

## Resumo

- Comece pelos adversários mais propensos a atacar a organização.
- Relacione as técnicas deles à prevenção, registro e detecção.
- Valide por exercícios purple team, não por suposições.
- As fontes de dados precisam existir para que as detecções funcionem.
- Relate a cobertura de forma simples e acompanhe-a ao longo do tempo.

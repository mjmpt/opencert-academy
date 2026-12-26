---
id: cysa-l-2.4
exam: cysa
exam_version: V4 (CS0-004), launched 2026-06-23
objective_ids:
- cysa-2.4
lang: pt-br
title: Tipos de controle, risco e programa de gerenciamento de vulnerabilidades
summary: Categorias e funções de controle, gerenciamento de patches e configurações, tratamento de riscos, exceções e gerenciamento da superfície
  de ataque.
origin: ai-draft
sources:
- url: https://csrc.nist.gov/pubs/sp/800/40/r4/final
  title: SP 800-40 Rev. 4, Guide to Enterprise Patch Management Planning (NIST)
  checked: 2026-11-23
  expect:
  - patch management
- url: https://csrc.nist.gov/glossary/term/compensating_controls
  title: Compensating controls (NIST CSRC glossary)
  checked: 2026-11-23
  expect:
  - compensating
- url: https://www.cisecurity.org/controls
  title: CIS Critical Security Controls (Center for Internet Security)
  checked: 2026-11-23
  expect:
  - controls
- url: https://csrc.nist.gov/pubs/sp/800/30/r1/final
  title: SP 800-30 Rev. 1, Guide for Conducting Risk Assessments (NIST)
  checked: 2026-11-23
  expect:
  - risk assessments
- url: https://csrc.nist.gov/pubs/sp/800/53/r5/upd1/final
  title: SP 800-53 Rev. 5, Security and Privacy Controls (NIST)
  checked: 2026-11-23
  expect:
  - controls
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
Um novo gerente de conformidade pergunta por que alguns controles no registro são rotulados como “preventivos” e outros “detectivos”, por que a política de firewall é “técnica” e a política de uso aceitável é “gerencial”, e por que a administração assinou uma “aceitação de risco” para um sistema legado. Os rótulos importam porque orientam auditorias, orçamentos e ordem de trabalho. Esta lição apresenta o vocabulário de tipos de controle e tratamento de risco que a próxima lição aplicará a um programa de gerenciamento de vulnerabilidades.
:::

## O que você precisa saber

### Categorias de controle

Controles de segurança são agrupados conforme quem ou o que os executa.

| Categoria | Significado | Exemplos |
| --- | --- | --- |
| Gerencial (administrativa) | Políticas, decisões de risco e governança | Política de segurança, avaliação de risco, análise de fabricante |
| Operacional | Práticas diárias realizadas por pessoas | Treinamento de conscientização, resposta a incidentes, guardas |
| Técnica | Implementada em hardware, software e configuração | Regras de firewall, MFA, criptografia, EDR |
| Física | Protege o ambiente físico | Fechaduras, crachás, câmeras, cercas |

O NIST SP 800-53 organiza seu catálogo em famílias de controle, como controle de acesso, auditoria e prestação de contas, gerenciamento de configuração, resposta a incidentes e avaliação de riscos. Muitas organizações mapeiam seus próprios controles para famílias desse tipo.

### Funções de controle

Um controle também tem uma finalidade:

| Função | Finalidade | Exemplo |
| --- | --- | --- |
| Preventiva | Impedir um evento antes que aconteça | Aplicação de patches, MFA, segmentação de rede |
| Detectiva | Identificar um evento enquanto ocorre ou depois | Alertas SIEM, IDS, revisão de logs, monitoramento da integridade dos arquivos |
| Corretiva | Reduzir danos e restaurar após um evento | Restaurar backup, recriar imagem, aplicar correção |
| Dissuasória | Desencorajar invasores | Banners de aviso, câmeras visíveis, avisos legais |
| Compensatória | Substituir o controle usual quando ele não é viável | Isolar sistema sem patch, monitoramento adicional |
| Diretiva | Orientar as ações das pessoas | Políticas, padrões, procedimentos |
| Reativa | Agir durante um incidente | Playbook de contenção |

Um único mecanismo pode ter várias funções. Um firewall impede conexões não autorizadas e as detecta por meio do registro de logs.

### Conceitos de risco

- **Risco** é a possibilidade de perda, combinação da probabilidade de uma ameaça explorar uma vulnerabilidade com o impacto. O NIST SP 800-30 descreve a avaliação de risco como identificação de ameaças, vulnerabilidades, probabilidade e impacto.
- **Risco inerente** existe antes dos controles. **Risco residual** permanece depois deles. **Apetite** e **tolerância a risco** expressam quanto a organização aceita.
- **Opções de resposta ao risco:**
  - **Mitigar (reduzir):** aplicar controles.
  - **Transferir (compartilhar):** seguro ou contrato transfere o impacto financeiro.
  - **Evitar:** interromper a atividade arriscada.
  - **Aceitar:** conviver conscientemente com o risco residual, mediante aprovação.
- **Registro de riscos.** Lista acompanhada de riscos com responsável, classificação, tratamento e data de revisão.
- **Termos quantitativos.** Expectativa de perda única (SLE) é o valor do ativo multiplicado pelo fator de exposição. Expectativa de perda anual (ALE) é a SLE multiplicada pela taxa anual de ocorrência. Se uma falha puder custar 200.000 em um evento e tiver 10% de chance anual, a ALE será 20.000. Um controle que custa 5.000 por ano é fácil de justificar.

### Gerenciamento de vulnerabilidades como processo de risco

Gerenciamento de vulnerabilidades é o ciclo contínuo de identificar, avaliar, tratar e relatar vulnerabilidades. Usa termos de risco: cada achado representa um risco a classificar e tratar com uma das opções acima.

### Outros termos relacionados ao objetivo

- **Gerenciamento da superfície de ataque.** Descoberta contínua de ativos expostos.
- **Zero-day.** Vulnerabilidade ainda sem correção do fabricante. Controles passam a priorizar detecção, controles compensatórios e resposta rápida.
- **Políticas, padrões e procedimentos.** A política declara a intenção, os padrões definem requisitos e os procedimentos indicam etapas.
- **Frameworks.** CIS Critical Security Controls fornece salvaguardas priorizadas. Muitas organizações usam esse recurso para decidir o que implementar primeiro.

## Como funciona na prática

Classifique e trate um achado real para aplicar o vocabulário.

**Achado:** Um servidor de arquivos legado executa um sistema operacional no fim de vida. Contém desenhos de engenharia, e sua substituição está planejada para o próximo ano.

**Etapa 1: classifique o risco.** Probabilidade: média, alcançável pela rede de engenharia e sem patches. Impacto: alto, por conter propriedade intelectual. Classificação: alta. Estimativa anual: valor do ativo de 500.000, fator de exposição de 0,4 e SLE de 200.000. Taxa anual de ocorrência de 0,25 resulta em ALE de 50.000.

**Etapa 2: escolha uma resposta.** Opções:

| Opção | Custo anual | Risco residual |
| --- | --- | --- |
| Aceitar | 0 | Alto, ALE 50.000 |
| Substituir agora | 120.000, pagamento único | Baixo |
| Isolar e monitorar (compensatório) | 8.000 | Médio, ALE reduzida para cerca de 10.000 |
| Transferir (seguro cibernético) | Prêmio de 15.000 | Impacto financeiro coberto, perda de dados permanece |

Você recomenda isolar e monitorar agora e substituir conforme o cronograma. Justifica-se gastar 8.000 para reduzir a ALE em 40.000.

**Etapa 3: registre os controles por tipo.**

```text
Controle                                  Categoria    Função
Isolamento de rede para 3 hosts           Técnico      Preventivo (compensatório)
Monitoramento de integridade de arquivos em compartilhamentos    Técnico      Detectivo
Revisão semanal de acesso pelo proprietário dos dados       Operacional  Detectivo
Plano de desativação com data              Gerencial    Corretivo
Cópia de backup offline, teste de restauração        Técnico      Corretivo
```

**Etapa 4: documente e aprove.** O registro de riscos informa o responsável (diretor de engenharia), tratamento (mitigar, provisório), classificação residual (média), próxima revisão (90 dias) e aprovador. Se o responsável optar por aceitar, o registro indicará a decisão, com data e assinatura.

**Etapa 5: meça.** Relate exceções abertas, sua duração e quantas expiraram. Uma exceção vencida sem decisão representa falha de governança.

### Controle ou resposta ao risco: como distinguir

Pergunte: “É algo que implementamos ou uma decisão que tomamos sobre um risco?”. Implementar MFA é um controle. Comprar seguro é transferir risco. Escrever uma política é um controle diretivo. Decidir, com aprovação, não implantar MFA em um sistema específico é aceitar o risco.

### Exemplo resolvido: classificar controles e opções de tratamento

O responsável por um serviço de folha de pagamento informa que uma atualização não pode ser implantada antes do processamento de fim de mês. A equipe tem uma política de acesso, um processo de aprovação de mudanças, uma restrição de rede e uma revisão diária da atividade privilegiada. Essas medidas têm funções diferentes. A política e o processo de aprovação orientam o comportamento. A restrição de rede é uma salvaguarda técnica que reduz quem pode alcançar o serviço. A revisão da atividade é uma medida de detecção. Nenhum desses fatos, por si só, prova que a vulnerabilidade subjacente foi corrigida.

A avaliação de risco começa pelos limites do sistema e pela função de negócio. O analista confirma quais dados de folha são processados, quem depende do serviço e se o componente vulnerável é alcançável pelas conexões permitidas. O responsável pelo serviço documenta as consequências de uma interrupção durante o prazo de processamento. Em seguida, operações verifica se a atualização pode ser testada em um sistema representativo e se há uma implantação reversível. A análise considera tanto o risco de manter a falha quanto o risco operacional de alterar o serviço sob pressão.

A equipe avalia as opções de tratamento. Pode reduzir o risco limitando a acessibilidade e monitorando o acesso restante enquanto prepara uma correção testada. Pode evitar o risco desativando temporariamente a função afetada, se o negócio puder operar sem ela. Pode transferir parte do impacto financeiro por meio de contrato ou seguro apropriado, reconhecendo que a transferência não elimina a exposição técnica. Um líder autorizado pode aceitar o risco residual por um período definido. Cada opção tem um responsável e requisitos de evidência.

O registro da decisão identifica o aprovador, declara o escopo, vincula as evidências de exposição e as salvaguardas e define uma data de revisão anterior ao próximo ciclo importante de processamento. Também identifica o responsável pela correção e as condições que exigem reavaliação imediata, como uma mudança no acesso de rede ou novas informações sobre exploração. Na revisão, a equipe verifica se os controles declarados continuam funcionando e se a atualização planejada chegou aos testes. Se as condições mudarem, a aceitação anterior deixa de responder à questão de risco atual. Assim, a operação dos controles e a governança de risco permanecem conectadas sem serem confundidas.

:::predict Um departamento quer aceitar o risco de um sistema sem correção porque a janela de manutenção conflita com um prazo de negócio. O que o analista de segurança deve diferenciar na recomendação?
Explique a probabilidade e o impacto atuais, os controles que já reduzem a exposição e o risco restante. Identifique quem tem autoridade para aceitar esse risco residual e por quanto tempo. O analista pode recomendar uma decisão, mas uma exceção aprovada é uma escolha de governança, não um controle técnico nem prova de correção. Defina uma data de revisão e um plano concreto de tratamento para que a decisão possa mudar com as circunstâncias.
:::

```oca-lab
{
  "id": "cysa-24-control-risk-branch-v1",
  "type": "branch",
  "title": "Revise uma decisão temporária de risco",
  "start": "decision",
  "nodes": {
    "decision": {
      "prompt": "A folha de pagamento não pode receber a atualização antes do fim do mês. A restrição de rede foi verificada e o responsável pelo sistema solicita uma exceção. Qual é a próxima etapa de governança?",
      "choices": [
        {
          "label": "Marque a vulnerabilidade como corrigida porque o acesso está restrito",
          "verdict": "avoid",
          "outcome": "A falha não resolvida desaparece do registro de correção.",
          "explain": "Uma salvaguarda compensatória pode reduzir o risco, mas não elimina a condição vulnerável."
        },
        {
          "label": "Apresente o risco residual e as salvaguardas a um responsável autorizado pelo risco",
          "verdict": "best",
          "outcome": "A decisão é tomada por um aprovador responsável com evidências delimitadas.",
          "explain": "O analista explica o risco e os controles; o responsável autorizado aceita ou rejeita o risco residual.",
          "next": "review"
        }
      ]
    },
    "review": {
      "prompt": "O aprovador aceita o risco até o fim do mês. O que deve constar no registro da exceção?",
      "choices": [
        {
          "label": "Responsável, escopo, evidências de controle, expiração, data de revisão e chamado de correção",
          "verdict": "best",
          "outcome": "A decisão temporária pode ser verificada e reavaliada.",
          "explain": "Um registro datado relaciona o risco residual aceito ao tratamento e à validação em andamento."
        },
        {
          "label": "Uma anotação permanente de que a área de negócio aprovou o atraso",
          "verdict": "avoid",
          "outcome": "Ninguém fica responsável pela reavaliação ou correção.",
          "explain": "Para continuar significativa, a aprovação precisa de escopo, responsável e prazo final."
        }
      ]
    }
  }
}
```

:::warning Erros comuns
- **Confundir categoria e função do controle.** Técnico descreve como foi implementado; preventivo descreve o que faz. Um controle tem as duas classificações.
- **Chamar todo controle compensatório de equivalente.** Ele deve oferecer proteção comparável, o que precisa ser verificado.
- **Aceitar risco sem responsável.** A equipe de segurança não pode aceitar riscos de negócio em nome da empresa.
- **Tratar transferência de risco como remoção.** O seguro paga após uma perda. O incidente ainda ocorre.
- **Tratar números precisos como fatos.** Estimativas quantitativas são aproximadas. Documente as premissas.
- **Não definir data de revisão.** Os riscos mudam. Um registro sem revisão fica desatualizado.
:::

:::exam-lens Foco do exame
- Classifique controles por categoria e função.
- Reconheça controles compensatórios e detectivos em um cenário.
- Escolha uma resposta ao risco, mitigar, transferir, evitar ou aceitar, e justifique.
- Calcule SLE e ALE a partir de valores fornecidos.
- Explique como o gerenciamento de vulnerabilidades usa conceitos de risco.
:::

## Resumo

- Controles têm categoria (gerencial, operacional, técnica, física) e função (preventiva, detectiva, corretiva, dissuasória, compensatória, diretiva).
- Respostas ao risco incluem mitigar, transferir, evitar e aceitar. Registre-as com um responsável.
- Risco residual é o que permanece após os controles.
- SLE e ALE atribuem valores financeiros aproximados para comparar opções.
- Trate achados de vulnerabilidade como riscos a classificar, tratar e revisar.

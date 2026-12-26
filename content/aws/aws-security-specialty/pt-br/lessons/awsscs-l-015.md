---
id: awsscs-l-015
exam: aws-security-specialty
exam_version: SCS-C03, in use beginning 2025-12-02
objective_ids:
- awsscs-incident-2.2
lang: pt-br
title: Coordenar as ações de resposta a incidentes da triagem à recuperação
summary: Transforme um alerta de segurança na nuvem em uma resposta autorizada e com escopo definido, evidências e restauração verificada do serviço.
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/wellarchitected/latest/security-pillar/operations.html
  title: Operations, Security Pillar
  checked: '2026-12-13'
  expect:
  - Operations is the core of performing incident response
  - these phases do not necessarily happen sequentially
- url: https://docs.aws.amazon.com/security-ir/latest/userguide/recover.html
  title: Recover, AWS Security Incident Response User Guide
  checked: '2026-12-13'
  expect:
  - restore systems to normal operation
  - AWS Security Incident Response does not directly help with recovery of systems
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
Uma empresa de software para o setor de saúde recebe vários alertas de segurança relacionados em duas contas da AWS. Um alerta diz respeito a um acesso incomum a um bucket de armazenamento, enquanto outro informa a criação de um novo recurso de computação em uma Região desconhecida. O comandante da resposta precisa mobilizar as equipes para conter danos imediatos, determinar o escopo, preservar evidências e restaurar o serviço, sem presumir que toda ação siga uma sequência fixa.
:::

## O que você precisa saber

### Use as fases da resposta como modelo de trabalho

A AWS descreve as operações de resposta a incidentes por meio das fases de detecção, análise, contenção, erradicação e recuperação. A detecção identifica um possível evento. A análise determina se ele é um incidente e avalia seu escopo. A contenção limita o impacto. A erradicação remove recursos ou artefatos não autorizados e trata as causas. A recuperação restaura os sistemas a um estado seguro conhecido e os monitora para verificar se a ameaça não retorna. Essas fases ajudam as equipes a organizar o trabalho, mas não são uma lista rígida que sempre avança uma única vez e em ordem.

Por exemplo, novas evidências durante a recuperação podem revelar que outra conta foi afetada. A equipe retorna à análise e à contenção. Uma primeira medida de contenção pode ocorrer antes de se conhecer todo o escopo, caso a atividade destrutiva esteja em andamento. O comandante deve informar o que se sabe, o que ainda é incerto e por que a ação é urgente. Isso evita apresentar uma suposição como conclusão e permite que os responsáveis reduzam o risco imediato.

### Determine o escopo e preserve evidências úteis

Crie uma linha do tempo do caso com a origem do alerta, os horários dos eventos, a conta, a Região, a entidade principal, os identificadores dos recursos e as ações tomadas. Diferencie o horário do evento do horário da detecção. Uma descoberta tardia pode chegar depois que um invasor já se deslocou para outro recurso. Use o CloudTrail, os logs de serviço, a telemetria de rede, o histórico de configuração e os registros do aplicativo que abranjam as contas e o período relevantes. Verifique se cada fonte estava habilitada e se os dados foram retidos. Se um registro não estiver disponível, informe essa limitação em vez de inferir que o evento não ocorreu.

Amplie o escopo para além do recurso indicado no alerta. Identifique identidades relacionadas, caminhos de rede, armazenamentos de dados, snapshots, imagens e recursos criados pela mesma entidade principal. Pesquise em todas as contas e Regiões que as credenciais ou o mecanismo de implantação podem alcançar. Os responsáveis pelas contas locais podem conhecer dependências que a equipe central não consegue ver.

A preservação deve ser proporcional ao incidente. Retenha os logs, as descobertas, as políticas de recursos e as configurações relevantes antes de fazer alterações que possam sobrescrevê-los. Restrinja o acesso às evidências e registre quem é responsável por sua custódia. Siga os processos internos jurídicos, de privacidade e regulatórios quando houver possibilidade de envolvimento de dados confidenciais. Um serviço na nuvem ou uma equipe de suporte pode fornecer orientações dentro dos limites do serviço, mas o cliente continua responsável por decidir quais evidências reter e por implementar as medidas corretivas.

### Escolha a contenção com base no impacto e na reversibilidade

As decisões de contenção equilibram o dano em andamento, a disponibilidade do serviço, as necessidades de evidência e a facilidade de reverter a ação. Alguns exemplos são isolar uma instância, revogar uma sessão de função, negar acesso a um bucket, desativar uma chave ou bloquear uma rota de rede. A ação adequada depende do recurso e dos recursos atuais do invasor. Uma política que nega todo acesso pode interromper rapidamente a atividade de uma entidade principal, mas também pode parar cargas de trabalho legítimas. Um grupo de segurança restritivo pode bloquear novos caminhos de rede enquanto uma conexão existente e rastreada continua ativa.

Prepare esses controles antes de um incidente. Mantenha o acesso de emergência separado, teste se os responsáveis pela resposta conseguem acessar as contas necessárias e defina quem pode autorizar ações de alto impacto. Uma ação de emergência deve especificar os recursos afetados e o efeito esperado para os negócios. Registre a autoridade que aprovou a ação e o resultado. Se houver automação, deixe explícita a seleção dos alvos e teste-a em um ambiente seguro. Um caractere curinga amplo pode transformar o comprometimento de um único recurso em uma interrupção generalizada.

### Separe a erradicação da restauração

A erradicação remove a ameaça e corrige a vulnerabilidade que a permitiu. Isso pode envolver excluir recursos não autorizados, revogar credenciais, corrigir software vulnerável, restringir políticas de confiança ou substituir um sistema comprometido. Preserve as evidências necessárias antes da remoção. Se a causa raiz continuar desconhecida, evite declarar que a erradicação foi concluída apenas porque um comando foi executado com sucesso ou uma verificação não encontrou problemas.

A recuperação restaura o serviço a partir de um estado confiável e verifica tanto a segurança quanto a disponibilidade. Avalie se é necessário recriar a imagem de um sistema, substituí-lo por uma configuração de referência confiável, restaurar dados ou avançar para uma implantação corrigida. Teste o serviço restaurado e seus controles de segurança. Confirme se o registro está ativo e se o monitoramento consegue detectar a recorrência do comportamento original. Uma resposta saudável do endpoint não prova que o invasor ainda não pode usar outra credencial ou recurso.

| Decisão | Pergunta a resolver | Evidências a registrar |
|---|---|---|
| Analisar | Esta atividade não foi autorizada e o que mais está no escopo? | Descoberta, linha do tempo dos eventos, identidades e recursos afetados |
| Conter | Qual ação interrompe o dano com impacto aceitável? | Alvo, alteração, aprovação, resultado da validação |
| Erradicar | Que acesso ou artefato não autorizado deve ser removido? | Causa raiz, evidências da remoção, incertezas restantes |
| Recuperar | Um serviço confiável pode voltar a operar com segurança? | Origem da compilação ou restauração, verificações funcionais, status do monitoramento |
| Revisar | Qual controle ou processo falhou e quem é responsável pela correção? | Ação corretiva, responsável, prazo, resultado do novo teste |

### Encerre com acompanhamento sob responsabilidade definida

O trabalho pós-incidente transforma observações da resposta em melhorias concretas. Identifique a falha de detecção, a fragilidade no controle de acesso, a limitação de registro ou a falta de clareza sobre responsabilidades que atrasou a resposta. Atribua cada ação a um responsável, com prazo de conclusão e uma forma de verificar a correção. Atualize os manuais de resposta e pratique as etapas alteradas. Uma análise retrospectiva não deve expor credenciais nem dados pessoais desnecessários; deve preservar detalhes técnicos suficientes para que a organização aprimore os controles e reduza o tempo de resposta.

## Como funciona na prática

O alerta do bucket mostra leituras incomuns feitas por uma função assumida. Uma detecção separada informa a criação de uma nova instância em outra Região. O comandante abre um único registro de incidente e cria duas frentes de trabalho: investigação de identidade e acesso a dados, e investigação do recurso de computação. A equipe de identidade primeiro valida a chave de acesso e o emissor da sessão. A equipe de plataforma verifica se a nova instância veio de uma implantação aprovada. Nenhuma das equipes presume que horários coincidentes provem que um alerta causou o outro.

O comandante pede ao responsável pelo armazenamento que aplique uma restrição de acesso com escopo definido, preservando a política original do bucket e os registros relevantes do CloudTrail. A equipe de identidade revoga as sessões atuais da função envolvida depois de confirmar que ela não é necessária para uma tarefa crítica em andamento. A equipe de plataforma isola a instância desconhecida e registra suas conexões de rede originais. Essas são ações de contenção. Elas ainda não determinam como as credenciais foram expostas nem se houve cópia de dados.

Durante a análise, os investigadores descobrem que um processo de compilação gravou uma credencial temporária em um artefato de diagnóstico compartilhado. Eles revisam o histórico de acesso ao artefato, identificam outras funções disponíveis para esse pipeline e pesquisam atividades de API relacionadas. A instância desconhecida não faz parte da mesma sequência de acesso, então as equipes a documentam como um evento separado e validam seu responsável antes de removê-la. Isso impede que uma conexão plausível, mas sem comprovação, leve a uma ação destrutiva.

Para erradicar a ameaça, o responsável remove o artefato, corrige a saída do processo de compilação, alterna qualquer chave de longo prazo exposta nele e restringe a confiança e as permissões da função. A equipe substitui a instância desconhecida por uma implantação validada somente depois de coletar as evidências necessárias. Para a recuperação, testa o pipeline com uma nova sessão, confirma que o acesso ao bucket corresponde ao uso aprovado e monitora a repetição de acessos da origem suspeita. O comandante registra as verificações de recuperação e mantém o monitoramento pelo período definido no plano de resposta a incidentes.

Uma revisão final identifica ações com responsáveis: impedir a criação de artefatos com credenciais, emitir alertas sobre o uso não aprovado de funções e ensaiar a revogação de sessões. Cada ação tem um responsável, um prazo e um novo teste. Encerre o caso depois de confirmar que as ameaças foram contidas, as evidências foram retidas e os riscos não resolvidos foram atribuídos a responsáveis.

:::predict Um alerta mostra acesso incomum a um bucket e outro relata computação nova em uma Região desconhecida. Qual fase da resposta o comandante deve priorizar?
O comandante deve orientar a análise imediata e a contenção direcionada em paralelo, com base no risco apresentado por cada recurso. A equipe deve preservar os registros de acesso relevantes, confirmar a pessoa responsável pela computação e a conta, e restringir a atividade claramente não autorizada com controles reversíveis. Não deve esperar um inventário completo antes de reduzir o dano ativo. Ao mesmo tempo, a equipe de resposta deve evitar alterações amplas no bucket ou na conta até compreender as dependências legítimas. Novas evidências podem levar a equipe de volta à análise, por isso registre decisões, responsáveis e horários no registro do incidente.
:::

:::warning Armadilhas comuns
- **Tratar as fases como uma sequência de mão única.** Retorne à análise quando novas evidências alterarem o escopo.
- **Presumir que o recurso indicado no alerta representa todo o incidente.** Acompanhe identidades e atividades de API relacionadas nas contas e Regiões relevantes.
- **Esperar ter certeza enquanto o dano continua.** Use uma medida de contenção proporcional e reversível e documente sua justificativa.
- **Apagar configurações antes de preservá-las.** Mantenha a política original, o estado do recurso e os registros de eventos necessários para a análise.
- **Considerar uma verificação do serviço como prova de recuperação segura.** Valide também a causa raiz, os controles de identidade, os registros e o monitoramento de ameaças.
- **Encerrar o caso com lições vagas.** Atribua ações corretivas específicas, responsáveis, prazos e critérios para novos testes.
:::

:::exam-lens Foco no exame
- Aplique as fases de detecção, análise, contenção, erradicação e recuperação a um incidente em evolução.
- Equilibre a rapidez da contenção com as necessidades de evidência, disponibilidade e reversibilidade.
- Correlacione descobertas com o histórico de identidades, recursos e eventos para avaliar o escopo.
- Restaure a partir de um estado seguro conhecido e verifique se a ameaça não retorna.
- Transforme as descobertas do incidente em melhorias de controle atribuídas a responsáveis e passíveis de teste.
:::

## Resumo

- As fases de resposta a incidentes orientam o trabalho, mas podem se sobrepor ou se repetir.
- Determine o escopo de identidades, recursos, Regiões e acesso a dados usando a telemetria retida.
- Escolha a contenção de acordo com o recurso e a ameaça e registre seu impacto operacional.
- A erradicação remove a causa; a recuperação verifica um estado confiável do serviço.
- Encerre com melhorias atribuídas a responsáveis e uma forma de testar cada uma.

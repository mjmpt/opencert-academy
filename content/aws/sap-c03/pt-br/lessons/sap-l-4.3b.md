---
id: sap-l-4.3b
exam: sap-c03
exam_version: exam guide for SAP-C03 (no version number or date shown on the guide pages read)
objective_ids:
- sap-4.3
lang: pt-br
title: 'Operações resilientes: margem de capacidade, backups funcionais e procedimentos de continuidade'
summary: A margem é dimensionada pela falha que ela deve sobreviver. Um exercício de restauração converte a política de backup em evidência de
  recuperação. O acesso preparado com antecedência decide a velocidade do incidente. Direitos de exclusão de backup são uma fronteira de segurança.
  Procedimentos de continuidade são operações, e não documentos.
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/aws-backup/latest/devguide/what-is-backup.html
  title: What is AWS Backup (AWS)
  checked: 2026-12-10
  expect:
  - aws backup
- url: https://docs.aws.amazon.com/autoscaling/ec2/userguide/as-what-ec2-auto-scaling.html
  title: Amazon EC2 Auto Scaling (AWS)
  checked: 2026-12-10
  expect:
  - auto scaling
- url: https://docs.aws.amazon.com/wellarchitected/latest/framework/welcome.html
  title: AWS Well-Architected Framework (AWS)
  checked: 2026-12-10
  expect:
  - well-architected framework
- url: https://docs.aws.amazon.com/AmazonCloudWatch/latest/monitoring/WhatIsCloudWatch.html
  title: What is Amazon CloudWatch (AWS)
  checked: 2026-12-10
  expect:
  - cloudwatch
- url: https://docs.aws.amazon.com/systems-manager/latest/userguide/systems-manager-automation.html
  title: AWS Systems Manager Automation (AWS)
  checked: 2026-12-10
  expect:
  - automation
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
Um serviço passa na revisão de disponibilidade no papel: duas zonas, backups automatizados, e um runbook. Uma evacuação real de zona mostra então a zona sobrevivente a 95 por cento de capacidade, uma restauração de backup leva seis horas porque ninguém a ensaiou, e o engenheiro de plantão não tem permissão para escalar a conta standby. Você precisa de um projeto de resiliência operacional em que margem, prova de restauração e acesso são projetados antes de serem necessários.
:::

## O que você precisa saber

### Margem de capacidade para perda de zona e de componente

O projeto multi-zona só ajuda quando a capacidade sobrevivente consegue carregar a carga de produção. Uma arquitetura rodando duas zonas a 70 por cento cada perde metade da capacidade em uma falha de zona e sobrecarrega a sobrevivente, produzindo tempos limite em cascata que parecem uma segunda falha. O planejamento de margem dimensiona a frota para que a perda da maior zona, ou do maior conjunto de falhas de instância, ainda atenda à demanda de pico dentro dos objetivos de latência. Mínimos de Auto Scaling refletem esse dimensionamento para sobrevivência, e não a carga média, e testes de carga provam o comportamento na capacidade de sobrevivência, com caches frios e filas drenando. Pools de conexões de banco de dados, portas NAT e cotas de vazão fazem parte do mesmo inventário de margem, porque um sobrevivente de computação que não consegue se conectar ou transferir na taxa exigida não sobreviveu de fato.

A margem tem um preço que o projeto declara explicitamente. Rodar na capacidade dimensionada para sobrevivência, em operação normal, parece desperdício nos períodos calmos, razão pela qual o requisito de resiliência registra o cenário de falha que a justifica e o objetivo de nível de serviço que ela protege. Picos sazonais são previstos na capacidade mínima antes que o pico chegue. Cotas de dependências de terceiros, como limites de taxa dos provedores de pagamento e throttles de API gateway, são elevadas antes dos eventos de pico, porque aumentos de cota são operações lentas que não podem ser improvisadas durante um incidente. O exame espera respostas de margem atreladas a um cenário nomeado de falha, em vez de um chamado genérico por capacidade extra.

O gerenciamento de cotas é a disciplina de margem esquecida que exercícios de continuidade expõem. Cotas de serviço para instâncias, balanceadores de carga, NAT gateways, requisições KMS e throttles de API são tetos no nível da conta que a capacidade planejada pode atingir durante o escalonamento para sobrevivência ou a promoção em DR, produzindo falhas que parecem defeitos de arquitetura, enquanto os aumentos de cota estão pendentes. Pedidos de cota levam tempo, às vezes dias, então o projeto de continuidade inventaria as cotas por conta em relação aos cenários de sobrevivência e de recuperação, requisita aumentos antes das temporadas de pico e dos exercícios, e alarme perto da utilização do teto. Cotas de dependências de terceiros se comportam de modo idêntico, com provedores de pagamento e APIs SaaS limitando por taxa o tráfego de recuperação que a plataforma presumiu estar disponível. Revisões de margem em tempos de paz que ignoram cotas certificam um projeto que as contas não têm permissão para rodar. Exercícios de restauração de backup revelam os mesmos tetos pela outra direção, porque frotas restauradas requisitam as mesmas famílias de instância e volumes da produção. O padrão profissional mantém um registro de cotas de propriedade da engenharia de plataforma, revisto trimestralmente e antes de cada exercício importante ou evento de pico, para que a capacidade de continuidade seja autorizada, além de projetada. Margem que não pode ser lançada não é margem.

### Backups que são restaurações provadas

Um backup é uma capacidade de recuperação apenas quando uma restauração foi cronometrada e verificada. Cofres do AWS Backup centralizam planos de backup entre serviços, com regras de retenção e de ciclo de vida, e cópias entre contas protegem contra comprometimento no nível da conta e exclusão acidental pela equipe de carga. Janelas de recuperação point-in-time para bancos de dados encolhem a perda de dados por erros lógicos, enquanto cópias imutáveis, com Object Lock, protegem contra exclusão no estilo ransomware. Ensaios de restauração em contas isoladas medem a duração, validam testes de fumaça do aplicativo contra os dados restaurados, e registram o ponto de recuperação e o tempo de recuperação alcançados, por conjunto de dados. Achados como concessões KMS ausentes na conta de restauração ou AMIs obsoletas são corrigidos como defeitos de pipeline, e não descobertos durante um incidente real.

O projeto de backup separa as camadas de dados pela necessidade de recuperação. Os dados de pagamento recebem cópias frequentes e protegidas, com automação de restauração testada. Dados analíticos recebem cópias programadas, ajustadas ao custo de reconstrução deles. Dados efêmeros de cache podem não precisar de backup nenhum, porque podem ser regenerados, e pagar para fazer backup deles é desperdício. A proteção contra exclusão, por bloqueio de cofre e negação de SCP à exclusão de backups fora da função de administrador de backup, fecha o caminho do ransomware em que um atacante exclui os backups primeiro. O requisito de continuidade é atendido quando um exercício de restauração, e não um documento de política, demonstra os números que a liderança aprovou.

### Procedimentos, acesso e comunicação durante eventos de continuidade

Procedimentos de continuidade falham no acesso e na comunicação mais do que na tecnologia. Funções de plantão pré-autorizadas, por conjuntos de permissões do Identity Center, alcançam contas de produção e de standby com MFA, runbooks do Systems Manager executam sob funções delimitadas de automação, e o acesso de quebra-vidro é guardado em cofre, com alarmes e revisão pós-uso. Templates de comunicação para clientes, reguladores e interessados internos existem antes do incidente, com tomadores de decisão nomeados para failover de tráfego, promoção de dados e atualizações públicas de status. Linhas do tempo de incidentes são reconstruídas a partir da evidência centralizada do CloudTrail e do CloudWatch na conta de arquivo de logs, que sobrevive ao comprometimento da conta de carga.

Procedimentos são exercitados em uma cadência que acompanha a taxa de mudança. Simulados de evacuação de zona, ensaios de restauração de backup, game days de interrupção de dependência e retorno às operações normais são operações programadas, com donos, e não teatro anual. Cada exercício compara os resultados alcançados com os objetivos de nível de serviço, e arquiva as lacunas contra arquitetura, pipeline ou treinamento. Requisitos de continuidade de negócio se conectam, por fim, às lições anteriores deste domínio: a estratégia de DR define os objetivos de recuperação, o projeto do raio de impacto limita as falhas, e os procedimentos operacionais provam ambos sob pressão. Um plano de continuidade que vive apenas em um documento não foi projetado, foi descrito.

## Como funciona na prática

Dimensione a capacidade mínima para a carga de sobrevivência, bloqueie os backups em uma conta central de cofres, e ensaie o acesso mais a restauração. O bloco de comandos lista cofres de backup, para que as configurações de cópia e de bloqueio possam ser auditadas.

```bash
aws backup list-backup-vaults --region us-east-1
aws backup describe-backup-vault --backup-vault-name payments-vault --region us-east-1
```

Passo 1: dimensione os mínimos de Auto Scaling e a capacidade de banco de dados para que a carga de pico rode dentro dos objetivos depois da perda da maior zona, e faça teste de carga da configuração de sobrevivência, com caches frios.

Passo 2: centralize os backups sob o AWS Backup, em uma conta de cofres, com regras de cópia, bloqueio de cofre e Object Lock onde exigido, e negue a exclusão de backups a funções de carga, por SCPs.

Passo 3: ensaie trimestralmente uma restauração em uma conta isolada, cronometrando a recuperação de dados, os testes de fumaça do aplicativo e as correções de concessões KMS, e registre os objetivos de recuperação alcançados por conjunto de dados.

Passo 4: pré-autorize conjuntos de permissões de plantão para as contas de produção e de standby, publique templates de comunicação e direitos de decisão, e execute um simulado de evacuação de zona que inclua as etapas de acesso e de notificação.

### Comparação

| Elemento de continuidade | Ponto de projeto | Prova |
| --- | --- | --- |
| Capacidade de sobrevivência | Mínimos dimensionados para o pico após a perda de zona | Teste de carga na configuração de sobrevivência |
| Backups centrais protegidos | Conta de cofres, com bloqueio e exclusão delimitada | Exercício cronometrado de restauração isolada |
| Acesso a incidente pré-autorizado | Conjuntos do Identity Center para produção e standby | Login do simulado sem concessões de emergência |
| Templates de decisão e comunicação | Donos nomeados para failover e status | Linha do tempo do exercício revista pelos interessados |
| Margem de cotas | Limites de serviço e de dependência elevados antes do pico | Inventário de cotas, com datas de revisão |

:::predict Após a perda de uma Availability Zone, a frota restante opera a 92 por cento da capacidade testada e um exercício de restauração não consegue descriptografar o backup na conta de recuperação. O que o responsável pela continuidade deve fazer antes de declarar que o projeto está pronto?
Trate os dois resultados como lacunas de prontidão. Dimensione e valide capacidade excedente suficiente para o cenário declarado de perda de componentes, e confirme que a conta de recuperação tem o acesso necessário à chave antes do próximo exercício de restauração. Teste uma restauração representativa na conta e na Região previstas e registre o tempo de recuperação obtido, o ponto de dados recuperado e as verificações do serviço. Restrinja as permissões de exclusão e alteração de chave a funções confiáveis. Um cronograma de backup documentado ou um valor nominal de capacidade não comprova que o caminho de recuperação funciona.
:::

```oca-lab
{
  "id": "sap-c03-continuity-capacity-restore",
  "type": "branch",
  "title": "Comprove a capacidade e a recuperação de backups durante uma falha",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "Após a perda de uma Availability Zone, a frota restante alcança 92 por cento da capacidade testada. O que o responsável pela continuidade deve fazer antes de considerar o projeto pronto?",
      "choices": [
        {
          "label": "Aceite o resultado porque o serviço permaneceu online durante este exercício.",
          "verdict": "avoid",
          "outcome": "O projeto demonstrou pouca capacidade excedente para um aumento adicional da demanda ou outra falha de componente.",
          "explain": "Sobreviver a um exercício não comprova capacidade suficiente para o cenário de falha declarado. Compare a carga observada com a demanda necessária e valide uma meta segura de capacidade excedente."
        },
        {
          "label": "Meça a capacidade restante em relação à carga necessária, defina uma meta de capacidade excedente e repita o teste de perda.",
          "verdict": "best",
          "outcome": "A equipe pode demonstrar se a frota restante sustenta o nível de serviço necessário após a perda testada.",
          "explain": "A capacidade excedente precisa ser dimensionada para a falha que o projeto afirma suportar. Registre a carga do teste, a capacidade restante e o resultado percebido pelo usuário. Depois, valide a meta revisada em um exercício.",
          "next": "second"
        }
      ]
    },
    "second": {
      "prompt": "Há um backup, mas o exercício de restauração anterior não conseguiu descriptografá-lo na conta de recuperação. Qual é a próxima evidência necessária?",
      "choices": [
        {
          "label": "Considere a lacuna resolvida depois de confirmar que a tarefa de backup foi concluída com êxito.",
          "verdict": "avoid",
          "outcome": "A equipe ainda não tem evidências de que a conta de recuperação consiga descriptografar ou restaurar os dados.",
          "explain": "Uma tarefa de backup concluída com êxito não testa as permissões de recuperação, o acesso à chave, a duração da restauração nem a usabilidade da aplicação. É preciso repetir e documentar o teste da condição de restauração que falhou."
        },
        {
          "label": "Restaure uma cópia representativa na conta e na Região previstas, valide o acesso à chave e as verificações do serviço, e registre o tempo de recuperação.",
          "verdict": "best",
          "outcome": "A equipe testa todo o caminho de recuperação, incluindo a dependência da chave e um resultado de serviço utilizável.",
          "explain": "Uma política de backup não comprova a recuperação. Confirme que a identidade de recuperação pode usar a chave necessária, execute a restauração e registre o tempo obtido e as evidências de validação."
        }
      ]
    }
  }
}
```

:::warning Armadilhas comuns
- Dimensionar a capacidade mínima para a carga média, de modo que a zona sobrevivente sobrecarrega após uma evacuação.
- Contar trabalhos de backup como prova de recuperação, sem nenhuma restauração cronometrada em uma conta isolada.
- Descobrir durante um incidente que o plantão não tem permissão na conta standby.
- Permitir que administradores de carga excluam backups e cópias de cofres na mesma conta.
- Elevar cotas de terceiros e de serviço apenas depois que o incidente de pico começa.
:::

:::exam-lens Foco do exame
- Dimensione a capacidade para o cenário de sobrevivência, e não para as médias.
- Prove a recuperação com restaurações cronometradas em contas isoladas.
- Pré-autorize o acesso a incidentes entre as contas de produção e de standby.
- Proteja os backups centralmente das equipes cujo comprometimento eles protegem.
- Exercite evacuação, acesso e comunicação juntos.
:::

## Resumo

- A margem é dimensionada pela falha que ela deve sobreviver.
- Um exercício de restauração converte a política de backup em evidência de recuperação.
- O acesso preparado com antecedência decide a velocidade do incidente.
- Direitos de exclusão de backup são uma fronteira de segurança.
- Procedimentos de continuidade são operações, e não documentos.

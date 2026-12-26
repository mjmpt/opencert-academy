---
id: sap-l-5.1b
exam: sap-c03
exam_version: exam guide for SAP-C03 (no version number or date shown on the guide pages read)
objective_ids:
- sap-5.1
lang: pt-br
title: 'Operar infraestrutura como código: deriva, atualizações, substituição e implantação multi-conta'
summary: A deriva é um sinal de processo, e não apenas um estado de recurso. O comportamento de substituição deve ser pré-visualizado para recursos
  com estado. Implantações percentuais limitam o raio de impacto da infraestrutura. A exclusão de pilha é uma decisão de governança de dados.
  Pipelines permanecem autoritativos quando os caminhos de console são restritos.
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/stacksets-concepts.html
  title: CloudFormation StackSets concepts (AWS)
  checked: 2026-12-10
  expect:
  - stacksets
- url: https://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/Welcome.html
  title: What is CloudFormation (AWS)
  checked: 2026-12-10
  expect:
  - cloudformation
- url: https://docs.aws.amazon.com/config/latest/developerguide/config-essentials.html
  title: AWS Config (AWS)
  checked: 2026-12-10
  expect:
  - aws config
- url: https://docs.aws.amazon.com/IAM/latest/UserGuide/best-practices.html
  title: Security best practices in IAM (AWS)
  checked: 2026-12-10
  expect:
  - security best practices in iam
  - least privilege
- url: https://docs.aws.amazon.com/cdk/v2/guide/home.html
  title: What is the AWS CDK (AWS)
  checked: 2026-12-10
  expect:
  - aws cdk
  - cloud development kit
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
Uma equipe de plataforma adota templates e depois descobre três problemas vivos. Alertas de deriva disparam semanalmente porque correções de incidente foram feitas no console, uma atualização de pilha tenta substituir um banco de dados de produção, e lançar uma correção de rede para 40 contas significa quarenta implantações manuais. Você precisa de operações de IaC que tratem a deriva, protejam recursos com estado, e implantem entre contas como uma operação controlada única.
:::

## O que você precisa saber

### Disciplina de detecção e correção de deriva

A detecção de deriva do CloudFormation compara os recursos vivos da pilha com o template, e relata estados de recurso com deriva, em sincronia, ou não verificado. A deriva é corrigida atualizando o template para corresponder a uma mudança viva intencional, revertendo a mudança viva por uma atualização de pilha, ou importando recursos criados fora do template, para que o template se torne o registro deles. Qual correção é a certa depende da intenção: uma abertura emergencial de firewall durante um incidente deve ser revista depois do incidente, e codificada com um chamado ou revertida com um registro de mudança. A aceitação silenciosa da deriva recria o ambiente gerenciado pelo console, com decoração de templates.

A deriva frequente em um tipo de pilha sinaliza um defeito de processo em vez de erro do operador. As causas incluem recursos que se automodificam, como a capacidade desejada do Auto Scaling gerenciada por políticas de escalonamento, controladores de terceiros gravando tags, e equipes com permissões de console que contornam o pipeline. Correções vivem na política do IAM que restringe o acesso mutável pelo console em contas de produção, no projeto de template que modela o comportamento automodificante, e em procedimentos de incidente que exigem uma mudança de acompanhamento no template dentro de uma janela definida. Ambientes CDK e Terraform têm conceitos análogos de deriva por operações de plano, e a disciplina operacional se transfere entre ferramentas.

O projeto da política de substituição protege o caminho de dados que as operações de pilha podem de outro modo destruir casualmente. Tabelas DynamoDB, instâncias RDS, buckets S3 e balanceadores de carga reagem de modo diferente à substituição, e as consequências vão de mudanças de endpoint que os clientes devem redescobrir até a indisponibilidade total de dados. A retenção por DeletionPolicy em um bucket preserva objetos através da exclusão da pilha, para um descarte governado posterior, enquanto políticas de snapshot em volumes e bancos de dados criam pontos de recuperação antes da substituição, e ambas as escolhas devem ser deliberadas por recurso em vez de texto copiado. A ordenação das atualizações importa dentro de uma pilha também, porque referências a grupos de segurança, políticas do IAM e configuração do aplicativo devem mudar em uma ordem que nunca deixe uma janela em que o aplicativo não consiga se autenticar ou se conectar. O comportamento de reversão completa o quadro, já que a reversão do CloudFormation restaura a configuração anterior dos recursos para muitas falhas, mas não pode desfazer dados gravados por um aplicativo parcialmente implantado. As equipes ensaiam a reversão de pilha em homologação com a mesma seriedade que a implantação, cronometrando a operação e verificando o estado dos dados após uma falha forçada. Implantações multi-conta adicionam controle de raio de impacto por implantação percentual e critérios de parada, transformando o pipeline central no sistema de segurança de mudança da organização para infraestrutura.

### Atualizações seguras e proteção contra substituição

Atualizações de pilha aplicam mudanças de template a recursos vivos. Algumas mudanças atualizam no lugar, outras substituem o recurso, e a substituição de recursos com estado, como bancos de dados, balanceadores de carga e volumes, pode causar indisponibilidade ou mudanças no caminho de dados. Conjuntos de mudanças pré-visualizam a ação por recurso antes da execução, o que é prática obrigatória para pilhas de produção com estado. Políticas de exclusão e políticas de substituição na atualização controlam o comportamento na substituição e na exclusão, como reter um bucket ou tirar um snapshot de um volume antes da exclusão, onde o projeto exige. A reversão diante de falha devolve a pilha ao estado anterior dela para muitas classes de erro, mas os dados gravados durante uma implantação parcial não são revertidos, então o planejamento de reversão no nível do aplicativo continua necessário.

O sequenciamento de atualizações protege migrações de dados. Mudanças de esquema de banco de dados são implantadas pelo pipeline do aplicativo, com etapas retrocompatíveis, e não como uma surpresa dentro de uma atualização de pilha de infraestrutura. Janelas de manutenção e procedimentos de snapshot antes de atualizar são registrados por pilha com estado. O exame espera que candidatos escolham conjuntos de mudanças, políticas de substituição e consciência de reversão para a produção, e rejeitem a aplicação direta de templates não revisados a recursos com estado. Uma operação de IaC que pode substituir um banco de dados de produção porque os parâmetros do template mudaram é uma falha de projeto mesmo quando o próprio template é válido.

### Implantação multi-conta e multi-Region

StackSets do CloudFormation implantam um template para várias contas e Regions a partir de uma conta de administração, com permissões gerenciadas pelo serviço por funções do IAM nas contas de destino. Opções de implantação controlam tolerância a falhas, concorrência e ordenação, como implantar para um percentual da frota antes de prosseguir. Essa implantação percentual é o equivalente em IaC à implantação canário para linhas de base de infraestrutura, e limita o raio de impacto de um template defeituoso de rede ou do IAM. Pipelines CDK e padrões de espaço de trabalho do Terraform resolvem o mesmo problema de distribuição nos ecossistemas deles, com disciplina de estado remoto e de bloqueio substituindo as mecânicas do StackSets.

A provisão de contas se conecta aqui: uma conta nova recebe StackSets de base para logging, Config, rede e IAM antes que as cargas pousem, o que é a automação de landing zone do Domínio 2 expressa como operações de IaC. Funções entre contas para a administração de StackSets são principais delimitados no modelo de segurança, e as próprias mudanças de template fluem pelo pipeline central, com revisão. A operação profissional de IaC cobre, portanto, correção de deriva, atualizações protegidas e implantação distribuída, como um único sistema cujos modos de falha são ensaiados, porque uma substituição não testada ou um defeito de distribuição é ele próprio uma classe de interrupção.

## Como funciona na prática

Ative a detecção programada de deriva, exija conjuntos de mudanças para pilhas com estado, e lance mudanças de base por percentual de StackSet. O bloco de comandos verifica o status da deriva e cria um conjunto de mudanças para revisão.

```bash
aws cloudformation detect-stack-drift --stack-name prod-network --region us-east-1
aws cloudformation create-change-set --stack-name prod-data --change-set-name review-2026-12 --template-body file://data.yaml --region us-east-1
```

Passo 1: agende semanalmente a detecção de deriva para pilhas de produção, roteie os achados de deriva para os donos das pilhas, com um prazo de correção, e restrinja mutações pelo console em produção por política do IAM, para que o pipeline seja o caminho normal.

Passo 2: exija revisão de conjunto de mudanças para toda atualização de pilha com estado, defina deliberadamente políticas de exclusão e de substituição por recurso, e tire snapshots de bancos de dados antes de atualizações que possam substituir instâncias.

Passo 3: converta as pilhas de base de contas para StackSets administrados a partir da conta central, e lance mudanças de template para um pequeno percentual de contas antes da implantação na frota completa.

Passo 4: depois de cada correção de incidente pelo console, arquive a correção de template ou a tarefa de reversão no acompanhamento do incidente, e feche a deriva apenas quando o estado vivo e o template concordarem, por registro de decisão.

### Comparação

| Operação | Protege contra | Mecanismo |
| --- | --- | --- |
| Detecção programada de deriva | Mudanças esquecidas pelo console | Relatório de deriva por recurso, aos donos |
| Revisão de conjunto de mudanças | Substituição-surpresa de recursos com estado | Pré-visualização das ações de atualização antes da execução |
| Implantação percentual por StackSet | Linha de base defeituosa alcançando toda conta | Implantação faseada da frota, com tolerância a falhas |
| Políticas de exclusão e de substituição | Perda acidental de dados na atualização ou remoção | Reter, tirar snapshot ou bloquear, conforme a intenção do recurso |
| Acesso de produção só pelo pipeline | Contorno da revisão sob pressão de tempo | Restrição do IAM, com logging de quebra-vidro |

:::predict Uma verificação de desvio da pilha detecta que um banco de dados de produção foi redimensionado manualmente pelo console, e a atualização proposta do template informa que substituirá o banco de dados. O que o operador deve fazer antes de aplicar a atualização?
Pause a atualização e reconcilie o estado implantado com o template pretendido. Inspecione o conjunto de mudanças e o comportamento de substituição do banco de dados com estado, confirme as evidências de backup e recuperação e obtenha a aprovação do responsável para qualquer janela de substituição necessária. Corrija o desvio pelo processo governado do template, com proteções e implantação gradual adequadas ao recurso. Não trate a correção de desvio como inofensiva quando ela puder substituir uma infraestrutura que contém dados. Registre o estado de destino aprovado e verifique-o após a implantação.
:::

:::warning Armadilhas comuns
- Aceitar a deriva semanal como ruído de fundo em vez de corrigir a intenção.
- Aplicar atualizações de template diretamente a bancos de dados de produção, sem uma pré-visualização por conjunto de mudanças.
- Implantar um template de rede para quarenta contas em concorrência total, sem escopo canário.
- Excluir pilhas cujos dados retidos e pilhas dependentes nunca foram verificados.
- Permitir mutação rotineira pelo console em contas de produção que são donas de pilhas.
:::

:::exam-lens Foco do exame
- Detecte a deriva em um cronograma e corrija-a por decisão, e não por hábito.
- Pré-visualize mudanças em pilhas com estado, com conjuntos de mudanças e políticas de substituição.
- Distribua linhas de base com StackSets, em percentuais faseados.
- Restrinja a mutação em produção a pipelines, com exceções registradas de quebra-vidro.
- Feche ciclos de incidente codificando ou revertendo mudanças emergenciais pelo console.
:::

## Resumo

- A deriva é um sinal de processo, e não apenas um estado de recurso.
- O comportamento de substituição deve ser pré-visualizado para recursos com estado.
- Implantações percentuais limitam o raio de impacto da infraestrutura.
- A exclusão de pilha é uma decisão de governança de dados.
- Pipelines permanecem autoritativos quando os caminhos de console são restritos.

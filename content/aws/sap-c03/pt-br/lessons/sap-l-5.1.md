---
id: sap-l-5.1
exam: sap-c03
exam_version: exam guide for SAP-C03 (no version number or date shown on the guide pages read)
objective_ids:
- sap-5.1
lang: pt-br
title: 'Projetar infraestrutura como código: templates, módulos e padrões reutilizáveis'
summary: Templates são a fonte da verdade auditável. Parâmetros carregam a variação de ambiente, módulos carregam a reutilização. Conjuntos de
  mudanças pré-visualizam o impacto antes da execução. A detecção de deriva torna as edições manuais visíveis. Segredos pertencem a um armazenamento
  de segredos, e não a templates.
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/Welcome.html
  title: What is CloudFormation (AWS)
  checked: 2026-12-10
  expect:
  - cloudformation
- url: https://docs.aws.amazon.com/cdk/v2/guide/home.html
  title: What is the AWS CDK (AWS)
  checked: 2026-12-10
  expect:
  - aws cdk
  - cloud development kit
- url: https://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/stacksets-concepts.html
  title: CloudFormation StackSets concepts (AWS)
  checked: 2026-12-10
  expect:
  - stacksets
- url: https://docs.aws.amazon.com/wellarchitected/latest/framework/welcome.html
  title: AWS Well-Architected Framework (AWS)
  checked: 2026-12-10
  expect:
  - well-architected framework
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
Engenheiros constroem cada ambiente à mão no console. A produção foi corrigida no lugar durante um incidente, a homologação difere da produção de maneiras não documentadas, e uma conta nova leva seis semanas de chamados para chegar a um estado conhecido. Você precisa de um projeto de infraestrutura como código, com templates revisados, ambientes parametrizados e módulos reutilizáveis que tornem os ambientes reproduzíveis.
:::

## O que você precisa saber

### Templates como fonte da verdade

A infraestrutura como código descreve recursos da AWS em templates declarativos que um serviço como o CloudFormation provisiona em ordem de dependência. Um template declara recursos, parâmetros, mapeamentos, condições e saídas, e o CloudFormation cria uma pilha cujos recursos são acompanhados como uma unidade. A deriva em relação ao template é detectável e corrigível, o que resolve o problema da correção em produção, tornando as mudanças manuais defeitos visíveis em vez de conhecimento tribal. Templates pertencem ao controle de versão, com revisão, validação automatizada e pipelines de implantação, para que a mudança de infraestrutura receba a mesma disciplina que a mudança de aplicativo. A criação pelo console continua útil para aprendizado, mas ambientes de produção só pelo console não podem ser auditados nem reconstruídos de forma confiável.

A parametrização separa a variação de ambiente da lógica de recursos. Um único template, com parâmetros para intervalos CIDR, tamanhos de instância, tags de conformidade e nome do ambiente, provisiona desenvolvimento, homologação e produção de modos diferentes sem bifurcações de template. Condições implantam recursos opcionais por ambiente, mapeamentos guardam valores regionais, como identificadores de AMI, que devem permanecer corretos por conta e Region. Saídas exportam valores compartilhados, como identificadores de VPC, para pilhas consumidoras. Valores sensíveis nunca são parâmetros simples guardados no controle de versão; eles referenciam o Secrets Manager ou strings seguras do SSM Parameter Store. O exame espera templates revisados, parametrizados e gerenciados quanto à deriva, e não uma captura de tela de cliques no console convertida a um arquivo uma vez.

Os testes de template separam a prática durável de IaC de jogar arquivos por cima do muro. O linting captura sintaxe e configurações incorretas comuns, a varredura de políticas captura defeitos de segurança, e pré-visualizações de plano ou de conjunto de mudanças em uma conta sandbox capturam surpresas de dependência e de substituição antes da produção. Testes no estilo unitário para construtos do CDK e testes de contrato de módulo para Terraform ou pilhas aninhadas protegem padrões reutilizáveis quando as equipes os refatoram, porque uma mudança em um módulo de rede que quebra saídas de sub-rede quebra toda pilha consumidora de aplicativo na implantação. A validação de parâmetros pertence ao mesmo portão, para que um CIDR inválido ou um nome de ambiente inválido falhe na validação do pipeline em vez de no meio da criação da pilha, com recursos parciais. A documentação gerada a partir de templates, incluindo descrições de parâmetros e contratos de saída, mantém os consumidores alinhados sem conhecimento tribal. Metadados de propriedade em todo template, como equipe, serviço e tags de alocação de custos aplicadas por padrão, tornam a deriva e os relatórios de custo acionáveis desde o primeiro dia. Organizações que investem nesses portões de pipeline descobrem que a velocidade de mudança de infraestrutura sobe em vez de cair, porque os revisores confiam nas pré-visualizações e nos testes, e as operações de pilha em produção viram implantações rotineiras em vez de riscos negociados. O exame espera que respostas de IaC incluam essa camada de testes e validação, ao lado da autoria de template.

### Modularidade e composição de pilhas

Templates grandes se tornam impossíveis de manter como arquivos únicos, então o projeto compõe pilhas por camada: rede, serviços compartilhados, dados, camadas de aplicativo e observabilidade. Pilhas aninhadas e StackSets do CloudFormation implantam o mesmo template entre contas e Regions a partir de uma conta central, que é como uma organização padroniza landing zones e linhas de base de carga. O AWS Cloud Development Kit permite que as equipes definam infraestrutura em linguagens de programação familiares e sintetiza para templates do CloudFormation, adicionando construtos, testes e bibliotecas reutilizáveis ao preço de uma etapa de síntese que a equipe deve entender e controlar. O Terraform é a alternativa multi-nuvem, com o próprio modelo de estado e de provedor, e o ponto profissional de projeto é ferramenta consistente, módulos revisados e disciplina de estado, em vez de lealdade a ferramenta.

O projeto de módulos responde a perguntas de reutilização com disciplina. Um módulo de VPC é dono da divisão CIDR, das camadas de sub-rede, das tabelas de rotas e do posicionamento de gateways, para que os módulos de aplicativo consumam sub-redes por saída em vez de redefinir redes. Um módulo de banco de dados é dono das escolhas de criptografia, backup, Multi AZ e grupos de parâmetros, por classe de ambiente. O impacto de mudança é contido porque uma atualização de módulo flui pelas pilhas donas dele, com conjuntos de mudanças e testes. Dependências circulares entre pilhas são um cheiro de projeto (design smell) resolvido dispondo as saídas na direção correta, em geral saídas de rede consumidas para baixo por pilhas de aplicativo. A deriva de homologação do cenário é prevenida quando os dois ambientes são instâncias parametrizadas das mesmas versões de módulo.

### Barreiras em código

Código por si só não torna a infraestrutura segura, então o projeto de IaC combina templates com política. Templates do CloudFormation são validados em pipelines, verificações no estilo cfn-lint e scanners de segurança como Checkov ou equivalentes tfsec para outras ferramentas capturam buckets públicos e volumes sem criptografia antes da implantação, e SCPs mais regras do Config oferecem a rede de segurança em tempo de execução quando um erro de template alcança uma conta. Conjuntos de mudanças pré-visualizam atualizações de pilha antes da execução, o que é o equivalente em IaC a uma execução simulada de implantação. Políticas de pilha podem proteger recursos críticos de exclusão ou atualização acidental durante operações de pilha.

Propriedade e ciclo de vida completam o padrão. Toda pilha tem um dono, um pipeline, uma cadência de revisão de deriva e um procedimento de exclusão que respeita a retenção de dados e as pilhas dependentes. O descomissionamento também é uma mudança de template, com snapshots e exportações tratados deliberadamente. Padrões de nomenclatura e de tags vivem nos templates e nas políticas de tags, para que a alocação de custos da lição do Domínio 3 sobreviva a reconstruções. A resposta profissional de IaC é, portanto, um código revisado, modular e verificado por políticas, com pipelines e correção de deriva, em que os ambientes são regenerados em vez de lembrados.

## Como funciona na prática

Divida o ambiente em pilhas em camadas, com parâmetros por ambiente, e implante pelos StackSets para as contas. O bloco de comandos cria uma pilha a partir do template de rede, com parâmetros de ambiente.

```bash
aws cloudformation create-stack --stack-name prod-network --template-body file://network.yaml --parameters ParameterKey=Environment,ParameterValue=prod ParameterKey=VpcCidr,ParameterValue=10.40.0.0/16 --capabilities CAPABILITY_NAMED_IAM --region us-east-1
```

Passo 1: coloque os recursos existentes de produção sob o controle de templates, importando-os ou reconstruindo-os em uma janela de manutenção, e registre toda mudança manual encontrada durante a importação como um defeito a prevenir.

Passo 2: fature os templates em pilhas de rede, dados, aplicativo e observabilidade, com saídas explícitas e parâmetros por ambiente. Remova segredos dos parâmetros e referencie o armazenamento de segredos em vez disso.

Passo 3: implante as pilhas por pipelines, com validação, varredura de segurança e revisão de conjuntos de mudanças. Use StackSets para lançar pilhas de base para contas novas, a partir da conta central.

Passo 4: ative a detecção de deriva em um cronograma, alarme sobre deriva, e corrija a deriva por mudança de template ou importação planejada, nunca aceitando edições de console como a nova verdade.

### Comparação

| Elemento de IaC | Propósito de projeto | Falha que previne |
| --- | --- | --- |
| Templates parametrizados | Um projeto, muitos ambientes | Templates bifurcados que derivam uns dos outros |
| Pilhas em camadas, com saídas | Mudança contida e dependências claras | Pilhas circulares e edições acidentais entre camadas |
| StackSets entre contas | Landing zone padronizada e linhas de base | Contas construídas à mão, com configurações inconsistentes |
| Conjuntos de mudanças e varredura | Pré-visualização e verificação de política antes de aplicar | Atualizações destrutivas-surpresa em produção |
| Detecção programada de deriva | Edições de console viram defeitos visíveis | Produção corrigida no lugar e esquecida |

:::predict Uma alteração revisada em um template propõe uma configuração de armazenamento público e inclui uma senha de banco de dados como valor padrão de um parâmetro. O que o revisor deve exigir antes de aprovar a mudança de infraestrutura?
Rejeite a exposição pública, a menos que um requisito aprovado a justifique, e remova a senha do template. Armazene o segredo em um serviço gerenciado de segredos e conceda à função de implantação ou de carga de trabalho somente o acesso necessário. Revise o conjunto de mudanças para entender o impacto real nos recursos, valide o template e as verificações de política e promova o mesmo artefato revisado entre os ambientes. Os parâmetros devem expressar variações de ambiente que não sejam segredos. O template e o histórico de mudanças continuam sendo a fonte de verdade auditável.
:::

:::warning Armadilhas comuns
- Construir produção no console e documentá-la depois, de memória.
- Bifurcar um template por ambiente, até homologação e produção codificarem sistemas diferentes.
- Guardar senhas de banco de dados como parâmetros simples de template no controle de versão.
- Aplicar atualizações de pilha sem conjuntos de mudanças em recursos de produção com estado.
- Aceitar a deriva como normal em vez de corrigi-la pelo template.
:::

:::exam-lens Foco do exame
- Defina a infraestrutura em templates revisados e parametrizados, sob controle de versão.
- Componha pilhas por camada, com saídas fluindo para as pilhas consumidoras.
- Implante linhas de base entre contas e Regions, com StackSets.
- Valide, varra e pré-visualize mudanças com conjuntos de mudanças antes de aplicar.
- Detecte e corrija a deriva em um cronograma.
:::

## Resumo

- Templates são a fonte da verdade auditável.
- Parâmetros carregam a variação de ambiente, módulos carregam a reutilização.
- Conjuntos de mudanças pré-visualizam o impacto antes da execução.
- A detecção de deriva torna as edições manuais visíveis.
- Segredos pertencem a um armazenamento de segredos, e não a templates.

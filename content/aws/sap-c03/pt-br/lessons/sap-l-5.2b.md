---
id: sap-l-5.2b
exam: sap-c03
exam_version: exam guide for SAP-C03 (no version number or date shown on the guide pages read)
objective_ids:
- sap-5.2
lang: pt-br
title: 'Pipelines DevSecOps: varredura, assinatura, portões de política e tratamento de segredos'
summary: O estágio acionável mais cedo é dono de cada verificação. Um segredo commitado é rotacionado, e não apenas removido do commit mais recente.
  Registros privados e assinatura protegem as entradas do build. Barreiras de execução sustentam os portões do pipeline, e não os substituem.
  Exceções precisam de donos e datas de expiração.
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/codebuild/latest/userguide/welcome.html
  title: AWS CodeBuild (AWS)
  checked: 2026-12-10
  expect:
  - codebuild
- url: https://docs.aws.amazon.com/codepipeline/latest/userguide/welcome.html
  title: What is AWS CodePipeline (AWS)
  checked: 2026-12-10
  expect:
  - codepipeline
- url: https://docs.aws.amazon.com/codeartifact/latest/ug/welcome.html
  title: AWS CodeArtifact (AWS)
  checked: 2026-12-10
  expect:
  - codeartifact
- url: https://docs.aws.amazon.com/secretsmanager/latest/userguide/intro.html
  title: What is AWS Secrets Manager (AWS)
  checked: 2026-12-10
  expect:
  - secrets manager
- url: https://docs.aws.amazon.com/config/latest/developerguide/config-essentials.html
  title: AWS Config (AWS)
  checked: 2026-12-10
  expect:
  - aws config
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
Um pipeline implanta em minutos, mas não varre nada. Uma biblioteca vulnerável alcançou a produção, um desenvolvedor commitou uma chave de API que o pipeline fielmente enviou, e um template de infraestrutura abriu o armazenamento para a internet até uma regra do Config notar, semanas depois. Você precisa de controles DevSecOps colocados no pipeline, onde eles param defeitos, com barreiras de execução como rede de segurança em vez de primeira linha.
:::

## O que você precisa saber

### Varredura de segurança no momento do build

O DevSecOps insere verificações automatizadas de segurança nos estágios de build e de implantação, para que os achados bloqueiem a promoção antes da exposição. A análise de composição de software encontra dependências vulneráveis nas saídas do build, a análise estática encontra falhas de código em código-fonte e templates, a varredura de segredos busca em commits e artefatos credenciais vazadas, e a varredura de imagens de contêiner encontra vulnerabilidades de sistema operacional e de bibliotecas em imagens antes da implantação. O Amazon Inspector pode varrer imagens de contêiner no ECR, políticas do CodeArtifact controlam a origem das dependências, e scanners de terceiros se integram como ações de build. Os achados são triados por severidade e corrigibilidade, com limites de bloqueio que equilibram segurança contra fluxo do pipeline, e processos de exceção, com expiração, para riscos aceitos.

O posicionamento da varredura segue a origem do defeito. Vulnerabilidades de dependência pertencem às verificações do estágio de build, contra o artefato que vai ser enviado. Falhas de template de infraestrutura pertencem à validação do pipeline, antes que StackSets ou CloudFormation os apliquem, sustentadas por SCPs e regras do Config em tempo de execução. Achados de execução do Inspector, do GuardDuty e do Security Hub retroalimentam como sinais de qualidade do pipeline para a próxima liberação. Uma varredura que roda apenas em um relatório mensal é arqueologia detectiva, enquanto uma varredura que condiciona a promoção é um controle. O exame espera que candidatos coloquem cada verificação no estágio acionável mais cedo possível.

O gerenciamento de exceções decide se os portões DevSecOps permanecem controles ou viram obstáculos que as equipes contornam. Toda promoção bloqueada, com uma severidade abaixo do limite de envio, precisa do mesmo tratamento: um dono, um chamado de remediação, uma data de expiração e uma justificativa de negócio registrada, revistos semanalmente, para que as exceções não fossilizem em aceitação permanente de risco. O ajuste de scanner segue disciplina semelhante, porque uma regra que dispara constantemente sobre padrões aceitos treina engenheiros a dispensar achados em bloco. A supressão de linha de base para o ambiente existente, aplicada uma vez com a aprovação da equipe de segurança, permite que os portões se concentrem nos defeitos novos que chegam pelo pipeline, onde o valor de prevenção se concentra. Métricas sobre promoções bloqueadas, envelhecimento de exceções e tempo de remediação de vulnerabilidades críticas mostram à liderança se o pipeline está melhorando a postura ou apenas gerando teatro. Controles de cadeia de suprimentos também precisam de ensaio, como um simulado de comprometimento de dependência que revoga uma versão de pacote, rotaciona credenciais expostas e reconstrói artefatos a partir do registro privado. A maturidade DevSecOps é medida, portanto, na higiene de exceções e na evidência de simulados, e não em logotipos de scanner num diagrama de pipeline.

### Segredos, assinatura e integridade da cadeia de suprimentos

O tratamento de segredos em pipelines é um ponto frequente de falha. Credenciais para implantações vivem no Secrets Manager ou no Parameter Store, atrás de funções delimitadas do pipeline, são injetadas em tempo de execução, e nunca entram no código-fonte, nos logs de build ou nas camadas de artefato. A varredura de segredos nos commits captura a chave de API commitada do cenário no ponto mais cedo, e a rotação cria a remediação quando um segredo vaza. A assinatura e a verificação de artefatos entre estágios provam que os bits implantados são os bits construídos, com políticas de repositório do CodeArtifact e recursos de assinatura de imagens fortalecendo a proveniência para cargas de contêineres.

A integridade da cadeia de suprimentos se estende às dependências. Registros privados espelham pacotes aprovados de origem, para que os builds não busquem artefatos arbitrários da internet no momento da implantação, fixação de dependências e arquivos de bloqueio tornam os builds reproduzíveis, e registros de proveniência conectam versões implantadas a commits e aprovações. As próprias funções do pipeline são protegidas por identidade sustentada por MFA, permissões delimitadas por estágio e auditoria do CloudTrail, porque o pipeline é agora o caminho mais direto até a produção. Credenciais de curta duração por federação OIDC para sistemas externos de build aplicam a lição de identidade ao próprio pipeline.

### Política como código e redes de segurança de execução

A política como código expressa regras de infraestrutura e de implantação que os pipelines impõem antes de aplicar a mudança. Scanners de template negam configurações públicas do S3, volumes sem criptografia e políticas do IAM amplas demais em pull requests. SCPs oferecem a rede de segurança organizacional que nenhum principal de conta pode exceder, regras do Config detectam deriva após a implantação, e o Security Hub pontua o resultado. Portões de aprovação permanecem para mudanças de alto risco, como abertura de rede ou migração de dados de produção, com o aprovador vendo os resultados da varredura e as pré-visualizações de conjuntos de mudanças em vez de um botão simples de implantar.

A integração com as operações completa o DevSecOps. Achados de scanners de produção criam itens de backlog do pipeline na fila da equipe dona, o envelhecimento de vulnerabilidades é medido como o envelhecimento de defeitos, e achados repetidos em um módulo de template acionam o redesenho do módulo em vez de exceções repetidas. Métricas cobrem cobertura de varredura, promoções bloqueadas, contagens de exceções e tempo médio de remediação de vulnerabilidades críticas. A resposta profissional é um sistema em camadas de controle: portões do pipeline param defeitos conhecidos, barreiras de execução capturam contornos de política, e achados operacionais alimentam o próximo build, em vez de qualquer compra única de scanner.

## Como funciona na prática

Adicione verificações de varredura e de segredos ao estágio de build, condicione a promoção a limites de severidade, e mantenha as SCPs como rede de segurança de execução. O bloco de comandos executa um formato de projeto do CodeBuild que inclui comandos de teste e de varredura na especificação de build dele.

```bash
aws codebuild start-build --project-name orders-build --region us-east-1
aws codeartifact list-packages --domain example-domain --repository orders-deps --region us-east-1
```

Passo 1: adicione ações de varredura de dependências, de segredos e de imagens ao estágio de build, com limites de severidade que bloqueiem a promoção. Configure repositórios privados do CodeArtifact para dependências aprovadas e fixe as versões em arquivos de bloqueio.

Passo 2: remova os segredos do pipeline do código-fonte e dos arquivos de ambiente para o Secrets Manager, atrás de funções delimitadas por estágio, rotacione toda credencial que já entrou no controle de versão, e ative a varredura de segredos nos commits.

Passo 3: adicione verificações de política de template a pull requests e à validação do pipeline, para que templates com armazenamento público e IAM amplo falhem antes da implantação, com barreiras do Config e SCPs mantidas como rede de segurança de execução.

Passo 4: roteie os achados de produção do Inspector e do Security Hub para o backlog da equipe dona, com métricas de envelhecimento, e revise semanalmente as contagens de exceções, para que os riscos aceitos permaneçam explícitos e expirantes.

### Comparação

| Ponto de controle | Captura | Rede de segurança |
| --- | --- | --- |
| Varredura de segredos no commit | Chaves vazadas no histórico de código-fonte | Runbook de rotação e escopo de credencial em tempo de execução |
| Varredura de dependências e de imagens no build | Bibliotecas vulneráveis no artefato enviado | Achados de execução do Inspector para o backlog |
| Verificações de política de template | Armazenamento público e IAM amplo em templates | SCPs impedem exceder, Config detecta deriva |
| Assinatura de artefatos e registros privados | Entradas de build adulteradas ou não aprovadas | Delimitação de função de implantação e auditoria do CloudTrail |
| Portões de aprovação em mudanças arriscadas | Impacto não revisado em produção | Pré-visualização do conjunto de mudanças e alarmes de implantação |

:::predict Um analisador encontra uma credencial de nuvem em um arquivo de compilação versionado, e a confirmação mais recente remove a sequência de texto. O que o responsável pelo pipeline deve fazer antes de considerar o achado resolvido?
Presuma que a credencial pode ter sido exposta. Revogue-a ou troque-a no serviço emissor, analise as evidências de uso e transfira a busca futura de segredos para um serviço aprovado de armazenamento de segredos, com uma função restrita à etapa. Remover a sequência mais recente não apaga a confirmação anterior nem invalida a credencial. Registre o responsável pelo incidente e a data de expiração de qualquer exceção. Depois, adicione uma barreira de verificação de segredos suficientemente cedo para impedir que outra credencial entre no histórico. Mantenha a assinatura dos artefatos e os controles do registro no pipeline para preservar a procedência da compilação.
:::

:::warning Armadilhas comuns
- Varrer mensalmente após a implantação e chamar o relatório de controle.
- Guardar credenciais de implantação em variáveis de ambiente de build visíveis nos logs.
- Bloquear todo achado de baixa severidade, até as equipes contornarem o pipeline para enviar.
- Aceitar achados de scanner de template público como exceções, sem expiração.
- Proteger o pipeline com uma única função ampla de administrador, para todos os estágios.
:::

:::exam-lens Foco do exame
- Condicione a promoção à varredura no momento de build de código, dependências, segredos e imagens.
- Mantenha os segredos do pipeline num armazenamento de segredos, sob funções delimitadas por estágio.
- Verifique a proveniência dos artefatos com assinatura e registros privados.
- Imponha a política de infraestrutura como código na revisão, com redes de SCP e Config.
- Retroalimente os achados de execução ao backlog do pipeline, com métricas de envelhecimento.
:::

## Resumo

- O estágio acionável mais cedo é dono de cada verificação.
- Um segredo commitado é rotacionado, e não apenas removido do commit mais recente.
- Registros privados e assinatura protegem as entradas do build.
- Barreiras de execução sustentam os portões do pipeline, e não os substituem.
- Exceções precisam de donos e datas de expiração.

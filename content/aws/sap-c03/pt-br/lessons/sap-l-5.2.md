---
id: sap-l-5.2
exam: sap-c03
lang: pt-br
title: "Projetar pipelines de CI/CD: estágios, estratégias de implantação e reversão"
summary: "['A CI constrói proveniência, a CD promove o artefato testado.', 'O azul-verde troca ambientes inteiros, o canário desloca percentuais medidos.', 'Caminhos de reversão diferem por estratégia e devem ser projetados.', 'Alarmes, e não temporizadores, devem conduzir a progressão canário.', 'O projeto do esquema decide se a reversão é real.']"
---

## Cenário

Liberações são uploads manuais para servidores nas tardes de sexta-feira. Builds acontecem no notebook de um único desenvolvedor, a reversão significa restaurar o backup da semana passada do sistema de arquivos do servidor, e uma liberação ruim alcançou todos os clientes de uma vez. Você precisa de um projeto de pipeline, com build e testes automatizados, estratégias de implantação faseadas e reversão medida, que torne liberar rotineiro e reversível.

## O que você precisa saber

### Estágios do pipeline, do commit à produção

Um pipeline de integração e entrega contínuas automatiza o caminho do commit de código à implantação em produção. O AWS CodePipeline orquestra estágios como origem, build com CodeBuild, testes, implantação em homologação, aprovação e implantação em produção, com ações invocando implantações em Lambda, CodeDeploy, ECS, EC2 e CloudFormation. O CodeBuild executa especificações de build que compilam, testam e empacotam artefatos no CodeArtifact ou no S3, com identificadores de versão. A infraestrutura é implantada com a mesma disciplina de pipeline do código do aplicativo, então uma liberação é uma unidade revisada de commit que cobre ambos. Ações de aprovação manual colocam um portão humano onde o risco de negócio exige, como migrações de banco de dados em produção, sem devolver todo o processo aos uploads manuais.

Detalhes do projeto do pipeline decidem a confiabilidade. A imutabilidade do artefato significa que o build testado é o build promovido, com a promoção movendo o mesmo artefato entre ambientes em vez de reconstruí-lo por ambiente. Cache nos builds, execução paralela de testes e variáveis de ambiente delimitadas por estágio controlam a velocidade. Notificações sobre falhas de estágio, histórico de implantação e linhagem de artefatos respondem ao que está rodando em produção e qual commit o produziu. O upload manual de sexta-feira falha em cada uma dessas propriedades: proveniência do build, promoção testada, implantação faseada e reversão são indefinidos.

A observabilidade do pipeline é o que torna a velocidade de entrega segura em vez de apenas rápida. Marcadores de implantação desenhados em painéis do CloudWatch correlacionam mudanças de erro e latência com liberações, em minutos, e o histórico de execução do pipeline liga um artefato de produção a commit, log de build e aprovações, para auditoria. A análise de falhas distingue falhas de build, de testes, de implantação e de fumaça pós-implantação, cada uma com donos e correções diferentes, enquanto um único estágio vermelho em um pipeline monolítico envia toda falha para a mesma fila. Critérios de promoção de ambiente devem ser explícitos por estágio, como taxas de aprovação em testes em homologação, resultados de testes de fumaça, tempo de observação (soak time) para canários e registros de aprovação para a produção. Políticas de retenção de artefatos mantêm candidatos a reversão implantáveis por uma janela definida, sem acumular armazenamento, e a configuração específica de ambiente é injetada no momento da implantação em vez de ser assada em artefatos por ambiente. O problema de liberação de sexta-feira no cenário era, no fundo, um problema de observabilidade, porque ninguém conseguia ver qual mudança causou qual sintoma. Pipelines que emitem esses sinais como saídas de primeira classe permitem que os operadores respondam a perguntas de liberação durante incidentes em vez de reconstruí-las a partir do histórico de chat.

### Estratégias de implantação e deslocamento de tráfego

O CodeDeploy suporta configurações de implantação que deslocam o tráfego gradualmente ou instantaneamente entre instâncias, contêineres ou versões do Lambda, com ganchos de ciclo de vida (lifecycle hooks) que executam validação antes e depois que o tráfego se move. A implantação azul-verde roda a versão nova ao lado da antiga, e troca o tráfego num ponto escolhido, o que atende aplicativos que precisam de separação completa de ambientes para comparação ou de reversão instantânea por troca de tráfego. A implantação canário desloca primeiro um pequeno percentual, observa sinais de erro e de latência, e depois progride. A implantação progressiva (rolling) substitui instâncias progressivamente, com o balanceador de carga absorvendo a mistura. Cada estratégia troca a duração da implantação pelo tempo de exposição de uma liberação defeituosa.

A reversão é um caminho projetado por estratégia. A reversão azul-verde redireciona o tráfego para o ambiente antigo ocioso. A reversão canário para a progressão e devolve o percentual deslocado. A reversão progressiva substitui as instâncias de novo com o artefato anterior. Aliases do Lambda e roteamento ponderado dão reversão no nível do aplicativo para o código de funções, enquanto migrações de banco de dados precisam de correção para frente ou de projetos retrocompatíveis, porque a reversão do código não reverte o esquema. Plataformas serverless e de contêineres integram controladores de implantação que automatizam trocas ponderadas, com reversão automática baseada em alarmes do CloudWatch. O exame espera que candidatos associem a estratégia às necessidades de reversão e aos sinais de observação, em vez de declarar o azul-verde uma resposta universal.

### Segurança e proveniência do pipeline

Credenciais de pipeline são alvos de alto valor, porque um pipeline comprometido pode implantar código arbitrário, com funções de produção. Funções de execução do pipeline são delimitadas por estágio, conexões de origem usam OAuth ou uma concessão delimitada de conexão, com privilégio mínimo, e artefatos são assinados ou, no mínimo, verificados por hash entre os estágios de build e de deploy. O CodeArtifact oferece um repositório gerenciado de artefatos, com políticas de domínio e de repositório para dependências internas, reduzindo a exposição da cadeia de suprimentos a partir de registros públicos. Ações de aprovação e segregação entre commit, aprovação e funções de infraestrutura impedem que uma única identidade faça tudo. O CloudTrail registra ações de pipeline e de implantação para auditoria.

A observabilidade da implantação fecha o ciclo. Alarmes de implantação sobre taxa de erro e latência da versão nova acionam parada ou reversão automáticas em estratégias canário. Testes de fumaça rodam contra o tráfego canário antes da progressão. Notas de liberação e marcadores de implantação nos painéis correlacionam incidentes com mudanças, o que é o hábito de excelência operacional de tornar visíveis mudanças pequenas e reversíveis. A resposta profissional de CI/CD cobre, portanto, proveniência do build, estratégias de tráfego faseadas, com reversão medida, identidade delimitada do pipeline e progressão conduzida por alarmes, e não meramente a presença de uma ferramenta de pipeline.

## Como funciona na prática

Construa uma vez com o CodeBuild, promova o mesmo artefato por homologação até a produção canário com o CodeDeploy, e ligue a reversão baseada em alarmes. O bloco de comandos cria um formato de CodePipeline para o serviço.

```bash
aws codepipeline create-pipeline --pipeline file://pipeline.json --region us-east-1
```

Passo 1: mova os builds para o CodeBuild, com uma especificação de build que compila, testa e empacota um artefato versionado. Armazene o artefato uma vez e promova esse artefato idêntico entre ambientes.

Passo 2: defina os estágios do pipeline para origem, build, implantação em homologação com testes de fumaça, aprovação manual em produção, e implantação em produção usando uma configuração canário que desloca primeiro um pequeno percentual.

Passo 3: anexe alarmes do CloudWatch sobre taxa de erro e latência da versão canário, para interromper a progressão e reverter o tráfego automaticamente, e registre o marcador de implantação para correlação de incidentes.

Passo 4: delimite as funções do pipeline e de implantação por estágio, assine ou verifique por hash os artefatos entre estágios, e execute um game day de reversão forçada, para que o caminho de reversão seja provado antes de ser necessário a sério.

### Comparação

| Estratégia | Padrão de tráfego | Formato de reversão |
| --- | --- | --- |
| Azul-verde | Ambiente novo ao lado do antigo, troca num ponto | Redirecionar o tráfego de volta ao ambiente antigo ocioso |
| Canário | Pequeno percentual progride com sinais de integridade | Parar a progressão e devolver o percentual deslocado |
| Progressiva | Instâncias substituídas progressivamente atrás do balanceador de carga | Substituir de novo com o artefato anterior |
| Ponderada por alias do Lambda | Roteamento percentual entre versões | Trocar os pesos de volta instantaneamente |
| Upload manual big bang | Tudo muda para todos de uma vez | Restauração de backup do sistema de arquivos, sob pressão |

A tabela é o atalho de decisão desta lição. Releia o cenário confrontando-o com ela e nomeie a linha que corresponde à restrição declarada no chamado, e não a linha que parece mais familiar.

## Armadilhas comuns

- Reconstruir o artefato por ambiente, de modo que a produção roda bits não testados.
- Escolher azul-verde para uma migração de banco de dados cuja mudança de esquema não pode reverter por tráfego.
- Promover canários sem limites de alarme, de modo que a progressão é um temporizador em vez de evidência.
- Dar ao pipeline uma função ampla de administrador, compartilhada por todos os estágios.
- Liberar na sexta-feira a partir de um notebook, com a reversão definida como restauração de backup do servidor.

## Foco do exame

- Construa uma vez e promova o artefato idêntico entre os estágios.
- Associe a estratégia de implantação às necessidades de reversão e de observação.
- Condicione a progressão a alarmes de erro e de latência, com aprovação onde o risco exige.
- Delimite a identidade do pipeline por estágio e proteja a linhagem dos artefatos.
- Mantenha mudanças de banco de dados retrocompatíveis, para que a reversão do código permaneça viável.

## Resumo

- A CI constrói proveniência, a CD promove o artefato testado.
- O azul-verde troca ambientes inteiros, o canário desloca percentuais medidos.
- Caminhos de reversão diferem por estratégia e devem ser projetados.
- Alarmes, e não temporizadores, devem conduzir a progressão canário.
- O projeto do esquema decide se a reversão é real.

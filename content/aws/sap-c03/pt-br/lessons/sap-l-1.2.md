---
id: sap-l-1.2
exam: sap-c03
exam_version: exam guide for SAP-C03 (no version number or date shown on the guide pages read)
objective_ids:
- sap-1.2
lang: pt-br
title: Integrar serviços gerenciados de IA e ML em arquiteturas de produção
summary: Serviços gerenciados de IA transformam tarefas padrão de extração e análise em chamadas de API. O SageMaker é para modelos personalizados
  treinados com os seus dados e implantados como endpoints. Limites de confiança e filas de revisão humana protegem a qualidade em entradas incertas.
  Armazenar as saídas uma vez evita custo repetido de chamada e torna os resultados reproduzíveis. Projeto de custo e privacidade pertence à integração,
  e não ao depois dela.
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/comprehend/latest/dg/what-is.html
  title: What is Amazon Comprehend (AWS)
  checked: 2026-12-10
  expect:
  - comprehend
- url: https://docs.aws.amazon.com/rekognition/latest/dg/what-is.html
  title: What is Amazon Rekognition (AWS)
  checked: 2026-12-10
  expect:
  - rekognition
- url: https://docs.aws.amazon.com/textract/latest/dg/what-is.html
  title: What is Amazon Textract (AWS)
  checked: 2026-12-10
  expect:
  - textract
- url: https://docs.aws.amazon.com/transcribe/latest/dg/what-is.html
  title: What is Amazon Transcribe (AWS)
  checked: 2026-12-10
  expect:
  - transcribe
- url: https://docs.aws.amazon.com/sagemaker/latest/dg/whatis.html
  title: What is Amazon SageMaker AI (AWS)
  checked: 2026-12-10
  expect:
  - sagemaker
- url: https://docs.aws.amazon.com/lexv2/latest/dg/what-is.html
  title: What is Amazon Lex V2 (AWS)
  checked: 2026-12-10
  expect:
  - lex v2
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
Uma empresa de logística recebe e-mails de clientes, documentos alfandegários como imagens e gravações de chamadas. Analistas abrem cada item à mão, copiam campos para uma planilha e marcam o sentimento para um relatório mensal. A empresa quer automação para extração de campos de documentos, marcação de sentimento e entidades, detecção de rótulos em imagens de encomendas danificadas e conversão de fala em texto nas chamadas, sem construir modelos por conta própria. Você precisa de uma arquitetura que chame serviços gerenciados de IA dentro do fluxo existente do aplicativo e trate falhas, custo e privacidade com sensatez.
:::

## O que você precisa saber

### Serviços gerenciados de IA substituem a construção de modelos

O Amazon Comprehend oferece processamento de linguagem natural como sentimento, entidades, frases-chave e detecção de informações de identificação pessoal em texto. O Amazon Rekognition analisa imagens e vídeo em busca de rótulos, rostos e textos em cenas. O Amazon Textract extrai texto, tabelas e pares chave-valor de documentos digitalizados e formulários. O Amazon Transcribe converte fala em gravações de áudio ou vídeo em texto e pode identificar quem fala. O Amazon Polly converte texto em fala natural, e o Amazon Lex constrói interfaces de conversação para bots de chat e de voz. Esses serviços aceitam uma chamada de API e devolvem uma saída estruturada, então a equipe que integra não projeta modelo nenhum: ela projeta preparação de entrada, convenções de chamada, validação de saída e armazenamento.

O trabalho de arquitetura passa para as bordas. As entradas são normalizadas primeiro: documentos são renderizados para um formato e tamanho suportados, o áudio está em um codec suportado, as imagens estão orientadas corretamente. As saídas são validadas contra os campos esperados e os limites de confiança, e itens de baixa confiança vão para uma fila de revisão humana em vez de falhar no fluxo. Os resultados são armazenados com o identificador do objeto de origem, para que um analista possa rastrear um número de fatura extraído até a digitalização. APIs em lote atendem a estoques de documentos com custo unitário menor e latência relaxada. APIs síncronas atendem a um upload interativo em que o usuário aguarda os campos extraídos. Escolher entre elas é uma decisão de latência e volume, e não de qualidade do modelo.

### Modelos personalizados com SageMaker quando serviços gerenciados não bastam

O Amazon SageMaker é a plataforma gerenciada para construir, treinar e implantar modelos personalizados. Você o usa quando a tarefa é específica dos seus dados, quando um serviço gerenciado não tem os rótulos ou o idioma necessários, ou quando precisa de controle sobre recursos e avaliação. Um fluxo típico prepara dados no S3, executa o treinamento em um notebook ou em um trabalho de treinamento, avalia o modelo em dados reservados, implanta um endpoint atrás de uma API de invocação e monitora deriva de dados e qualidade de previsão após o lançamento. Serviços gerenciados continuam melhores para tarefas padrão como sentimento genérico ou layouts padrão de documentos, porque carregam o trabalho de treinamento e escalonamento e são atualizados pelo provedor.

O projeto do endpoint importa tanto quanto a precisão do modelo. Um endpoint em tempo real cobra enquanto está em execução, então o tempo ocioso entre requisições é uma decisão de custo que pode favorecer uma opção de inferência serverless ou uma transformação em lote para pontuação offline. O aplicativo deve chamar o endpoint por uma camada de API com autenticação, limites de requisição e tempos limite, e deve guardar em cache ou armazenar previsões que não vão mudar. A conectividade privada por endpoints de VPC mantém o tráfego de inferência fora da internet pública onde a política exige. O versionamento e a avaliação em sombra protegem a produção: implante uma versão nova do modelo em uma fatia do tráfego, compare as saídas dela e promova ou reverta com base na qualidade medida, e não na esperança.

### Tratamento de dados, custo e controle de qualidade em torno das chamadas de IA

Serviços de IA processam dados de negócio, então o projeto do fluxo de dados faz parte da arquitetura. Classifique as entradas antes de enviá-las: um documento que contém dados pessoais precisa das mesmas escolhas de criptografia, controle de acesso e retenção que o sistema de origem. Use funções do IAM para a carga de trabalho chamadora, com permissões limitadas às ações e aos recursos específicos do serviço. Guarde entradas e saídas brutas no S3 com regras de ciclo de vida, porque reexecutar uma extração depois de uma mudança de prompt ou de modelo precisa dos artefatos originais. Faça a redação ou a tokenização de campos sensíveis antes de uma chamada de serviço quando a tarefa não precisar deles, por exemplo detectando entidades sem reter nomes no armazenamento de saída.

O custo acompanha chamadas e volume de dados, então projete para ele explicitamente. Processamento em lote, deduplicação por hash de conteúdo e cache de resultados estáveis cortam cobranças repetidas. Limites de confiança trocam automação por custo de revisão humana. O controle de qualidade é um recurso de produção, e não uma fase do projeto: amostre saídas quanto à precisão, acompanhe taxas de rejeição por tipo de documento e alarme quando formatos de entrada mudarem e a qualidade da extração cair. Uma atualização de modelo do provedor também pode mudar as saídas, então armazenar a versão do modelo e do serviço com cada resultado, e regras de reprocessamento para versões alteradas, mantém os resultados explicáveis meses depois.

## Como funciona na prática

Ligue o fluxo de documentos ao Textract e ao Comprehend a partir da fila de entrada existente. O bloco de comandos extrai texto e campos de uma fatura digitalizada e depois marca o e-mail do cliente que chegou junto com ela.

```bash
aws textract analyze-document --document file://invoice-scan.png --feature-types TABLES FORMS
aws comprehend detect-sentiment --text "The parcel arrived damaged and nobody replied to my email." --language-code en
```

Passo 1: a entrada grava cada documento e gravação no S3 com um registro de manifesto contendo cliente, canal e hora de chegada. Um evento do S3 ou da fila existente inicia um fluxo do Step Functions por item, para que novas tentativas e pausas de revisão humana não bloqueiem outros itens.

Passo 2: o fluxo chama o Textract para digitalizações, o Transcribe para gravações e o Rekognition para fotos de encomendas. Cada chamada grava a saída bruta em um bucket de resultados chaveado pelo objeto de origem. Uma etapa de validação confere os campos obrigatórios e os valores de confiança, e roteia itens de baixa confiança para uma fila de revisão com um link para a imagem de origem.

Passo 3: o canal de e-mail chama o Comprehend para sentimento, entidades e detecção de dados pessoais antes do armazenamento. Os dados pessoais encontrados em texto livre são mascarados na cópia analítica, enquanto a cópia operacional fica sob um controle de acesso mais estrito.

Passo 4: a geração do relatório lê as saídas validadas e armazenadas em vez de chamar os serviços de IA de novo. Acompanhe o custo por mil documentos e a taxa de revisão humana por tipo de documento, e alarme quando qualquer um dos dois se mover bruscamente após uma mudança de formato ou de modelo.

### Comparação

| Necessidade | Primeira escolha | Vá para o SageMaker quando |
| --- | --- | --- |
| Sentimento, entidades ou frases-chave em texto | API gerenciada do Amazon Comprehend | Rótulos personalizados ou linguagem de domínio são necessários |
| Campos e tabelas de formulários digitalizados | API gerenciada do Amazon Textract | Layouts são muito personalizados e precisam de templates treinados |
| Rótulos ou texto em imagens e vídeo | API gerenciada do Amazon Rekognition | Rostos ou objetos precisam de um modelo treinado personalizado |
| Fala em texto para gravações | API gerenciada do Amazon Transcribe | Vocabulário ou regras de oradores precisam de personalização |
| Uma previsão proprietária a partir dos seus dados | Serviço gerenciado não vai bastar | Treinamento no SageMaker e hospedagem de endpoint |

### Análise guiada: mantenha a saída do serviço separada dos dados comerciais aprovados

No fluxo de logística, cada tipo de entrada combina com um serviço gerenciado diferente: formulários alfandegários digitalizados precisam de extração de campos, gravações precisam de transcrição, imagens de encomendas precisam de identificação de objetos e o texto de e-mails pode ser classificado por sentimento ou entidades. A decisão operacional não se resume a escolher qual API chamar. Preserve o objeto de origem e sua identidade, armazene a resposta do serviço como resultado derivado e valide os campos obrigatórios antes que a planilha ou o relatório os utilize. Em caso de tempo limite, faça uma nova tentativa para o mesmo item em uma etapa de fluxo limitada, em vez de reiniciar todo o lote diário. Um resultado de baixa confiança ou malformado deve ir para uma fila de análise humana com a referência à origem e o motivo, sem se tornar silenciosamente um campo confiável. Acompanhe o volume de solicitações, o custo por tipo de documento, a taxa de novas tentativas e o percentual encaminhado para análise. Para proteger a privacidade, restrinja as entradas e saídas brutas ao grupo operacional. Crie uma cópia de análise com controle separado e oculte dados pessoais quando necessário. Isso permite rastrear o processo quando um analista contesta um campo e impede que uma resposta do serviço se torne oficial sem validação.

:::predict Uma digitalização alfandegária é processada duas vezes após um tempo limite temporário, e o relatório gerado agora mostra duas entradas de remessa. Como o fluxo deve impedir que dados incorretos cheguem ao relatório?
Use o objeto de origem e o ID do manifesto como chave estável de processamento, torne idempotentes as novas tentativas e armazene separadamente a saída bruta do serviço e os campos validados. Exija verificações de esquema e confiança antes de publicar um resultado. Encaminhe extrações ambíguas ou malformadas para análise humana e faça os relatórios consultarem somente a saída validada.
:::

:::warning Armadilhas comuns
- Chamar um serviço gerenciado de IA e gravar a saída bruta dele direto no sistema de registro, sem verificação de confiança nem caminho de revisão humana.
- Enviar dados pessoais não classificados para um armazenamento analítico porque o serviço de extração os devolveu, em vez de mascarar e separar as cópias.
- Reexecutar chamadas de IA a cada geração de relatório em vez de armazenar as saídas uma vez.
- Implantar um endpoint personalizado do SageMaker sem monitoramento de deriva, de modo que a qualidade decai sem ninguém perceber.
- Ignorar as diferenças de custo entre lote e síncrono em estoques grandes.
:::

:::exam-lens Foco do exame
- Associe tarefas padrão a serviços gerenciados de IA e reserve o SageMaker para modelos personalizados.
- Projete preparação de entrada, validação, limites de confiança e revisão humana em torno de toda chamada de IA.
- Armazene entradas, saídas e versão do serviço juntas, para que qualquer resultado possa ser reproduzido e auditado.
- Controle o custo com modos em lote, deduplicação, cache e resultados armazenados.
- Use funções do IAM, criptografia e minimização de dados para cargas que processam dados de negócio em serviços de IA.
:::

## Resumo

- Serviços gerenciados de IA transformam tarefas padrão de extração e análise em chamadas de API.
- O SageMaker é para modelos personalizados treinados com os seus dados e implantados como endpoints.
- Limites de confiança e filas de revisão humana protegem a qualidade em entradas incertas.
- Armazenar as saídas uma vez evita custo repetido de chamada e torna os resultados reproduzíveis.
- Projeto de custo e privacidade pertence à integração, e não ao depois dela.

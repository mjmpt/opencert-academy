---
id: sap-l-2.3b
exam: sap-c03
lang: pt-br
title: "Operação de governança: Config, Security Hub, Audit Manager e administração delegada"
summary: "['O Config registra o histórico de estado, o CloudTrail registra a atividade de API.', 'O Security Hub unifica achados e pontua contas em relação a padrões.', 'A administração delegada mantém a governança diária fora da conta de gerenciamento.', 'A evidência deve ser retida onde administradores de carga não possam adulterá-la.', 'Propriedade e prazos dos achados transformam painéis em remediação.']"
---

## Cenário

Uma equipe de segurança recebe achados de quatro consoles diferentes e ainda não consegue responder a uma pergunta simples do auditor: quais contas armazenam dados de titulares de cartão, elas estão criptografadas, e quem mudou as regras de rede no mês passado. Cada conta de carga roda os próprios scripts. Você precisa de operação central de governança, com uma única trilha de evidência, verificações contínuas de configuração e administração delegada que não exija a conta de gerenciamento para o trabalho diário.

## O que você precisa saber

### AWS Config como registro de configuração

O AWS Config registra mudanças de configuração para recursos suportados e as avalia em relação a regras. Uma regra pode expressar uma linha de base como volumes criptografados, grupos de segurança restritos, ou tags presentes nos recursos. Pacotes de conformidade empacotam uma linha de base de regras e remediações que pode ser implantada entre contas e Regions. O histórico de configuração responde ao que mudou, quando e por quem, no nível do recurso, complementando o CloudTrail, que registra a atividade de API. Agregadores coletam dados do Config em uma conta central de segurança para consultas em toda a organização, de modo que a pergunta do auditor se torna uma consulta em vez de quarenta visitas a contas.

A remediação do Config pode ser automatizada com runbooks de SSM Automation acionados por avaliações não conformes, para casos limitados e comprovados, como ativar sinalizadores de criptografia ou remover configurações de acesso público. Limites de automação importam: uma autorremediação que anexa permissões amplas se torna um risco novo. A governança detectiva combina, portanto, agregação central, propriedade de regras, runbooks de remediação com privilégio mínimo, e rastreamento de exceções para não conformidade aceita. O exame espera que o Config seja descrito como avaliação contínua de configuração com histórico, e não como um serviço de logging, e que seja distinguido da auditoria de API do CloudTrail.

A agregação de achados cria os próprios riscos operacionais quando a propriedade é vaga. Pontuações do Security Hub podem melhorar cosmeticamente enquanto achados críticos envelhecem, se as equipes suprimirem ou arquivarem achados sem evidência de remediação, razão pela qual regras de supressão precisam de justificativa, expiração e campos de dono, revisados como exceções. Pacotes de conformidade do Config implantados por StackSets também podem derivar em significado entre contas quando uma equipe central atualiza o pacote enquanto equipes de carga fixam versões mais antigas, então a versão do pacote se torna parte do registro de evidência. A cobertura do Inspector merece o mesmo ceticismo: instâncias e imagens de contêiner varridas são inventário verificável, e cargas não varridas descobertas em relatórios no estilo CMDB são lacunas de governança, e não recursos do scanner que alguém deva comemorar. A evidência do Audit Manager construída a partir dessas fontes herda a qualidade delas, então um controle marcado como satisfeito por uma verificação automática precisa de verificação por amostragem de que a verificação ainda avalia a classe de recurso que o auditor vai amostrar. O padrão operacional profissional trata, portanto, a precisão das ferramentas de governança como um sistema mantido, com relatórios de cobertura e revalidação por amostragem ao lado das pontuações principais que a liderança vê.

### Security Hub, GuardDuty e Inspector como fontes de achados

O AWS Security Hub centraliza achados de serviços como GuardDuty, Inspector, Macie, verificações de segurança do AWS Config e produtos parceiros em um esquema comum, pontuados em relação a padrões de segurança como o CIS AWS Foundations Benchmark e o AWS Foundational Security Best Practices. O GuardDuty analisa logs de CloudTrail, de fluxo de VPC e de DNS em busca de padrões de atividade maliciosa sem agentes. O Amazon Inspector varre instâncias EC2 e imagens de contêiner em busca de vulnerabilidades de software e exposição de alcançabilidade de rede. O Amazon Macie descobre dados sensíveis no S3. Os padrões do Security Hub produzem pontuações de conformidade por conta e por padrão, que é o painel que a liderança realmente lê.

O fluxo de achados precisa de projeto de triagem. Uma conta central de segurança recebe achados pela administração delegada, roteia itens de alta severidade para as equipes donas pelo EventBridge, e acompanha o estado de remediação no sistema de chamados. Ações personalizadas e regras de automação podem enriquecer ou suprimir falsos positivos conhecidos, com justificativa documentada. Pontuações sem dono decaem em ruído, então cada falha de padrão precisa de um dono da conta e um prazo. Essa camada operacional é o que transforma serviços detectivos em governança: a evidência é central, a propriedade é local, e o progresso é medido pela movimentação da pontuação do padrão em vez de pela contagem de achados isoladamente.

### Evidência de auditoria e administração delegada

O AWS Audit Manager coleta evidência para auditorias em relação a estruturas que ele oferece ou avaliações personalizadas que você define. As avaliações extraem evidência de regras do Config, controles do Security Hub e uploads manuais de evidência, e as organizam por controle para um auditor. A administração delegada atribui a administração de um serviço para a organização a uma conta membro, como a conta de segurança para o Security Hub e o GuardDuty, a conta de arquivo de logs para trilhas organizacionais do CloudTrail, e uma conta de rede para regras compartilhadas de resolvedor do Route 53. O trabalho diário de governança roda então a partir de contas membro, com funções delimitadas, em vez do root da conta de gerenciamento.

O projeto de evidência começa antes da auditoria. Os períodos de retenção para logs do CloudTrail no S3 com Object Lock, a retenção do histórico do Config, e a retenção do histórico de achados determinam o que pode ser provado meses depois. Evidência entre contas precisa que a conta de arquivo de logs receba cópias imutáveis que administradores de carga não possam alterar, o que é um problema de projeto de SCP e de política de bucket tanto quanto uma escolha de ferramenta. A pergunta do auditor do cenário é respondida unindo três fontes: o Config, para o histórico de estado dos recursos, o CloudTrail, para quem fez o quê, e os padrões do Security Hub, para o status dos controles. Nenhuma das três isoladamente responde à pergunta completa.

## Como funciona na prática

Centralize a agregação do Config e a administração delegada do Security Hub na conta de segurança, depois meça um padrão. O bloco de comandos cria uma visão de avaliação de regras organizacionais do Config pelo formato de CLI para listar regras na conta de auditoria.

```bash
aws configservice describe-rules --region us-east-1
aws securityhub get-findings --max-results 20 --region us-east-1
```

Passo 1: designe a conta de segurança como administradora delegada para Security Hub, GuardDuty e Inspector. Ative os padrões escolhidos, como AWS Foundational Security Best Practices e CIS AWS, e confirme que os achados se agregam a partir das contas de carga.

Passo 2: implante pacotes de conformidade do Config para linhas de base de criptografia, acesso público e tags pelos StackSets a partir da conta de segurança. Agregue os resultados centralmente e atribua a cada conta com falha um dono e uma data de remediação.

Passo 3: roteie achados de alta severidade pelo EventBridge para o sistema de chamados, com contexto de conta, recurso e padrão. Adicione automação apenas para remediações comprovadamente seguras, cada uma rodando sob uma função delimitada de SSM Automation.

Passo 4: monte a visão de evidência de auditoria no Audit Manager a partir dos controles do Config e do Security Hub para a próxima avaliação, com a retenção na trilha do arquivo de logs definida para cobrir a janela de auditoria e o Object Lock aplicado aos buckets de evidência.

### Comparação

| Serviço | Responde a qual pergunta | Padrão de dono central |
| --- | --- | --- |
| AWS Config | Qual é o estado do recurso e como ele mudou | Agregação para a conta de segurança |
| CloudTrail | Quem chamou qual API e quando | Trilha organizacional para o S3 do arquivo de logs |
| Security Hub | Como as contas pontuam em relação aos padrões | Conta de segurança como administradora delegada |
| GuardDuty e Inspector | Algo é malicioso ou vulnerável | Achados fluem para o Security Hub |
| Audit Manager | Conseguimos provar controles para um auditor | Avaliações construídas a partir de evidência automatizada |

A tabela é o atalho de decisão desta lição. Releia o cenário confrontando-o com ela e nomeie a linha que corresponde à restrição declarada no chamado, e não a linha que parece mais familiar.

## Armadilhas comuns

- Visitar quarenta contas à mão para responder a uma pergunta do auditor sobre criptografia e mudanças.
- Coletar achados sem dono, prazo ou caminho de chamado, de modo que as pontuações nunca se movem.
- Autorremediar com permissões amplas que criam um novo caminho de escalação.
- Permitir que administradores de carga alterem o bucket de evidência que prova a conformidade deles.
- Tratar o Config como um log de API, o que perde o detalhe de quem e quando que o CloudTrail oferece.

## Foco do exame

- Agregue o histórico do Config centralmente e avalie linhas de base com pacotes de conformidade.
- Centralize achados no Security Hub sob administração delegada e pontue padrões.
- Roteie achados para as equipes donas, com rastreamento de remediação.
- Monte evidência de auditoria a partir de fontes automatizadas, com retenção imutável.
- Use administradores delegados para que a governança rode sem a conta de gerenciamento.

## Resumo

- O Config registra o histórico de estado, o CloudTrail registra a atividade de API.
- O Security Hub unifica achados e pontua contas em relação a padrões.
- A administração delegada mantém a governança diária fora da conta de gerenciamento.
- A evidência deve ser retida onde administradores de carga não possam adulterá-la.
- Propriedade e prazos dos achados transformam painéis em remediação.

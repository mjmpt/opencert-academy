---
exam: aws-security-specialty
lang: pt-br
id: awsscs-l-004
title: Centralize a atividade da organização com o CloudTrail
summary: Projete uma trilha da organização e um destino S3 protegido que forneçam aos investigadores cobertura consistente
  de contas e Regiões.
---

## Cenário

Um provedor regional de software para saúde tem uma conta de gerenciamento e 14 contas de workloads no AWS Organizations. Durante uma auditoria, os investigadores descobrem que duas contas não têm histórico de API retido porque cada equipe configurou as trilhas de forma diferente. A liderança de segurança precisa de registros de atividade consistentes em uma conta controlada pela segurança, com uma forma de identificar falhas de entrega e preservar evidências.

## O que você precisa saber

### Escolha a fonte de eventos correta

O registro em log da AWS não é um único interruptor. O CloudTrail registra a atividade da conta por meio de eventos de API. Os eventos de gerenciamento descrevem operações do plano de controle, como criar uma função do IAM ou alterar um grupo de segurança. Os eventos de dados descrevem operações em recursos compatíveis, como atividade em nível de objeto do S3 ou invocações de funções do Lambda. Os eventos de dados são configurados separadamente e podem gerar um grande volume, portanto, limite-os aos recursos relevantes para a investigação. Uma trilha que captura eventos de gerenciamento não informa automaticamente quem leu um objeto confidencial.

O Histórico de eventos do CloudTrail é útil para revisar eventos de gerenciamento recentes em uma conta individual, mas não substitui um projeto durável de registro em log da organização. Uma trilha entrega arquivos de eventos aos destinos selecionados. O CloudTrail Lake oferece um armazenamento de dados de eventos consultável para análise. O Amazon S3 oferece armazenamento de longo prazo e integração com análises como o Athena. O CloudWatch Logs oferece pesquisas operacionais, métricas e alertas. Esses serviços resolvem problemas relacionados, mas diferentes. Decida qual registro é necessário, com que rapidez um analista precisa pesquisá-lo e por quanto tempo ele deve ser retido.

### Cobertura da organização e das Regiões

Uma trilha da organização pode registrar eventos da conta de gerenciamento e das contas-membro. A criação exige a conta de gerenciamento do Organizations ou um administrador delegado com as permissões necessárias. As trilhas da organização criadas pelo console da AWS abrangem várias Regiões e cobrem as Regiões habilitadas. É possível criar um projeto de Região única pela CLI, mas ele captura somente a Região principal. O comportamento das Regiões de adesão opcional também importa. Confirme as Regiões e partições habilitadas em vez de presumir que uma trilha central verá automaticamente todos os workloads futuros.

O CloudTrail cria uma cópia da trilha da organização nas contas-membro. Os membros podem inspecionar os detalhes e o status, mas não podem desativar nem alterar a trilha da organização. Essa divisão ajuda a impedir que um administrador de workload desative silenciosamente a coleta central. Novas contas-membro recebem a integração da trilha da organização. Quando uma conta sai, seus objetos anteriores permanecem no bucket de destino, para que a organização possa preservar evidências históricas de acordo com sua política de retenção.

### Proteja a entrega e as evidências

O bucket de destino deve permitir que o CloudTrail grave nos caminhos de objeto esperados. Um bucket dedicado reduz ambiguidades na política. A política do bucket deve restringir o principal de serviço do CloudTrail à trilha pretendida usando `aws:SourceArn`. Para a entrega da organização, permita a estrutura de caminhos das contas da organização e mantenha o prefixo consistente com a configuração da trilha. Evite concessões amplas de leitura pública ou entre contas. Separe as permissões de gravação do serviço das permissões de leitura dos investigadores.

A integridade da entrega faz parte da solução de registro em log. Uma trilha pode existir enquanto uma política de bucket, uma política de chave do KMS, um tópico do SNS ou uma função do CloudWatch Logs impede a entrega. Inspecione o status da trilha e os erros de validação após a criação e após alterações no destino. A AWS documenta que um destino configurado incorretamente pode provocar tentativas de nova entrega por 30 dias. Trate erros de entrega como um incidente na conta de monitoramento, não como um aviso estético do console.

A validação da integridade dos arquivos de log do CloudTrail adiciona arquivos digest que permitem ao investigador detectar se os arquivos de log entregues foram modificados ou excluídos. Habilitar o recurso provoca a entrega de arquivos digest, mas não executa a validação. A equipe deve executar a validação com a AWS CLI ou uma implementação adequada e preservar os resultados. A validação de integridade fortalece o tratamento de evidências, mas não prova que todas as fontes de eventos relevantes foram habilitadas. Cobertura e integridade são controles separados.

| Necessidade | Elemento de projeto adequado | O que não garante |
|---|---|---|
| Atividade de API em toda a organização | Trilha da organização, geralmente abrangendo várias Regiões | Os eventos de dados não são selecionados automaticamente para todos os recursos |
| Arquivo durável de eventos | Destino S3 com acesso e retenção controlados | Os analistas não recebem automaticamente consultas interativas rápidas |
| Pesquisa operacional e alertas | Integração com o CloudWatch Logs | Ela não substitui o arquivo S3 nem define a cobertura de eventos |
| Detecção de adulteração de evidências | Validação da integridade dos arquivos de log do CloudTrail | Habilitá-la não executa a validação nem comprova a completude das fontes |

## Como funciona na prática

Para o provedor, a equipe de segurança cria a trilha na conta de administrador delegado após confirmar que a delegação e as permissões do IAM estão configuradas. Ela seleciona uma trilha da organização que abrange várias Regiões, eventos de gerenciamento e seletores de eventos de dados para o pequeno conjunto de buckets S3 e funções confidenciais. O bucket de destino pertence a uma conta separada de arquivamento de logs. A equipe de segurança analisa a configuração da trilha e as políticas de destino antes de habilitá-la.

Em seguida, o operador verifica o status da trilha no console ou com a CLI. Um comando representativo para verificar o status é:

```bash
aws cloudtrail get-trail-status \\
  --name arn:aws:cloudtrail:us-east-1:111122223333:trail/org-security
```

O status retornado inclui o estado da entrega e campos de erro. A equipe verifica esses campos após alterar uma política de bucket ou do KMS e encaminha as falhas para um alerta. O comando verifica somente o status da trilha. Ele não confirma se todos os seletores de eventos desejados estão presentes, portanto, a equipe também analisa a configuração da trilha e testa um evento inofensivo em uma conta-membro.

Para o destino S3, os revisores inspecionam a política para confirmar o principal de serviço do CloudTrail, o caminho correto do objeto e uma condição de ARN de origem que corresponda à trilha da organização. Eles verificam as permissões de criptografia separadamente. Não resolvem um erro de acesso negado abrindo o bucket a todos os principais. Em vez disso, identificam qual camada de política rejeitou a entrega, alteram essa camada de forma restrita e confirmam que um novo objeto de log chegou.

A conta de arquivamento habilita a validação de integridade na trilha. O CloudTrail grava arquivos digest ao lado do arquivo de eventos, em uma pasta separada. Durante uma investigação, um analista valida os arquivos no local em que o CloudTrail os entregou. Se os logs forem copiados para outro local, o analista usa um método de validação compatível com esse local. O registro do caso inclui o identificador da trilha, o escopo de contas e Regiões, os seletores de eventos, o status da entrega, o resultado da validação e quaisquer lacunas conhecidas.

A equipe também testa o comportamento do ciclo de vida da conta. Ela cria uma conta de teste controlada na organização, executa uma alteração de API não confidencial e confirma que o evento aparece no caminho de conta esperado. Verifica uma Região habilitada e uma Região de adesão opcional somente se essa Região fizer parte do escopo de teste aprovado. Quando uma unidade de negócios solicita uma nova conta, a trilha da organização deve cobri-la sem exigir uma pilha de registro em log separada, controlada pela equipe. A equipe de segurança ainda confirma que os seletores de eventos de dados abrangem os recursos que precisam de auditoria em nível de objeto.

Para análise, o provedor envia eventos selecionados ao CloudWatch Logs para pesquisas operacionais de curto prazo e retém o arquivo S3 para investigações mais longas. Os analistas usam o CloudWatch Logs Insights para consultas direcionadas e o Athena para registros arquivados, quando apropriado. O resultado de uma consulta não é a fonte de verdade da cobertura de eventos. Antes de declarar que não houve atividade suspeita, um investigador verifica o intervalo de tempo, o escopo de contas e Regiões, a categoria de eventos e o status da entrega da trilha. “Nenhum evento correspondente” só tem significado se a fonte necessária estava registrando e entregando eventos durante esse intervalo.

## Armadilhas comuns

- **Presumir que uma trilha abrange automaticamente toda a organização.** Verifique se ela é uma trilha da organização e se as Regiões pretendidas estão incluídas.
- **Tratar eventos de gerenciamento como histórico de acesso a objetos.** Selecione eventos de dados para os recursos em que as operações em nível de objeto são relevantes.
- **Ignorar o status da entrega após a configuração.** Um recurso de trilha pode existir enquanto o destino rejeita gravações.
- **Corrigir a entrega ampliando o acesso ao bucket.** Corrija o principal, o caminho do recurso, a permissão de criptografia ou a condição de ARN de origem específica.
- **Habilitar a validação de integridade e presumir que os arquivos foram verificados.** Agende ou execute a validação e retenha o resultado.
- **Usar uma consulta sem resultados como prova de que não houve atividade.** Estabeleça a cobertura da fonte de eventos e a entrega bem-sucedida para o intervalo de tempo.

## Foco no exame

- Diferencie eventos de gerenciamento de eventos de dados de recursos e selecione a cobertura necessária.
- Escolha a coleta da organização e de várias Regiões quando for necessária cobertura centralizada das contas.
- Identifique a política do bucket de destino e as permissões de criptografia como dependências da entrega.
- Explique por que a validação de integridade do CloudTrail exige uma ação de validação separada.
- Combine armazenamento durável no S3 com um caminho adequado de pesquisa ou análise.

## Resumo

- Uma trilha da organização pode centralizar eventos das contas de gerenciamento e das contas-membro.
- O escopo de várias Regiões e o status das Regiões de adesão opcional afetam a cobertura.
- Os eventos de dados exigem seleção deliberada para recursos que precisam de auditoria detalhada.
- S3, CloudWatch Logs e CloudTrail Lake atendem a diferentes necessidades de armazenamento e análise.
- O status da entrega, a política do bucket e as permissões de criptografia devem ser verificados continuamente.
- A validação de integridade detecta alterações em arquivos entregues somente quando a validação é executada.

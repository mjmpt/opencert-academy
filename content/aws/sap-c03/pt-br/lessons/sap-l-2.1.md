---
id: sap-l-2.1
exam: sap-c03
lang: pt-br
title: "Projetar arquiteturas de segurança de identidade: principais, federação e privilégio mínimo"
summary: "['Pessoas se federam, cargas assumem funções, chaves são exceções.', 'Credenciais temporárias expiram e limitam o dano de um vazamento.', 'Conjuntos de permissões mapeiam funções de trabalho para contas centralmente.', 'Limites impedem administradores delegados de cunhar direitos excessivos.', 'Acesso não usado encontrado pelo Access Analyzer deve ser removido, e não arquivado.']"
---

## Cenário

Uma empresa com 300 funcionários e 20 contas da AWS ainda usa uma chave de acesso compartilhada de administrador por projeto, guardada em uma wiki. Ex-terceiros mantêm chaves funcionais meses depois de sair, e um desenvolvedor que pode criar funções pode conceder a uma função direitos completos de administrador. A liderança exige login único para pessoas, credenciais de curta duração para cargas de trabalho e permissões limitadas a cada função. Você precisa de uma arquitetura de identidade que remova chaves permanentes e impeça a escalação de privilégio.

## O que você precisa saber

### Principais e credenciais temporárias

Toda requisição à AWS é feita por um principal: o usuário root, um usuário do IAM, uma sessão de função do IAM, ou uma identidade federada mapeada para uma função. O usuário root existe uma vez por conta, pode fazer qualquer coisa, inclusive encerrar a conta, e deve carregar MFA sem chaves de acesso, usado apenas para as poucas tarefas reservadas a ele. Usuários do IAM são identidades de longa duração com senhas ou chaves de acesso. Eles continuam necessários em alguns caminhos legados, mas são o tipo de identidade com maior probabilidade de vazar, porque uma chave copiada para um notebook ou repositório concede acesso até alguém se lembrar de rotacioná-la ou removê-la. Funções do IAM carregam permissões sem credenciais permanentes, então uma carga de trabalho ou uma pessoa assume uma função e recebe credenciais que expiram.

Credenciais temporárias mudam o cálculo de risco. Uma credencial de sessão vazada expira em minutos a horas em vez de funcionar até uma revogação manual. Funções podem ser delimitadas por carga de trabalho, por tarefa e por ambiente, o que torna o privilégio mínimo praticável. Para computação, perfis de instância anexam funções a instâncias EC2, funções de tarefa delimitam tarefas ECS, e funções de execução do Lambda delimitam funções. Para pessoas, a federação pelo IAM Identity Center ou por um provedor de identidade externo entrega sessões de função após autenticação corporativa e MFA, e remove a necessidade de usuários do IAM por conta. A regra de arquitetura é simples de enunciar e difícil de adaptar depois: pessoas entram pela federação, cargas rodam por funções, chaves de longa duração são exceções com donos e datas de rotação.

### Federação e login único

O IAM Identity Center é o serviço da AWS para login central em várias contas de uma organização AWS. Os usuários se autenticam pelo próprio Identity Center ou por um provedor de identidade externo conectado, como Microsoft Entra ID ou Okta, com MFA imposto pelo provedor. O acesso é concedido por conjuntos de permissões anexados a um principal para contas específicas, e cada login produz uma sessão de função com apenas essas permissões. Desativar um usuário no provedor remove o acesso em todo lugar de uma vez, o que resolve o problema dos ex-terceiros do cenário. Conjuntos de permissões são versionados e podem ser gerenciados como código, e grupos do provedor podem mapear para conjuntos de permissões em vez de listas mantidas à mão conta a conta.

A federação para cargas de trabalho segue o mesmo instinto pelas políticas de confiança. Um fluxo do GitHub Actions, uma conta de serviço do Kubernetes ou um aplicativo no local pode assumir uma função quando a identidade externa apresentar alegações verificáveis, sob condições como repositório, branch ou cluster. A política de confiança, e não uma chave guardada, é a credencial. Tokens web de identidade de curta duração e serviços de metadados de instância são fontes dessas alegações. Onde um sistema legado realmente não consegue se federar, isole-o com um único usuário do IAM restrito, negue o login interativo no console, rotacione as chaves automaticamente, e registre um plano de expiração. Respostas de exame que guardam chaves em código, imagens ou arquivos de ambiente falham no objetivo de identidade de imediato.

### Privilégio mínimo como um ciclo de projeto

Privilégio mínimo significa que um principal recebe apenas as permissões que a tarefa dele exige, para os recursos que ela exige, sob as condições aplicáveis. Ele é alcançado de forma iterativa: parta de uma política gerenciada de função de trabalho, instrumente o uso real com a geração de políticas do IAM Access Analyzer a partir do histórico do CloudTrail e dos dados de último uso, remova permissões não usadas, e adicione condições como organização de origem, presença de MFA, região ou tags de recurso. Limites de permissões limitam o que um administrador delegado pode conceder, o que resolve o cenário em que um criador de funções podia cunhar administradores: o criador só pode anexar políticas dentro do limite, e o próprio limite exige separação de funções para ser modificado.

Caminhos de escalação de privilégio precisam de revisão deliberada. Criar uma função e anexar uma política poderosa, atualizar uma versão de política, passar uma função para um serviço, ou modificar uma política de confiança pode cada um se tornar uma etapa de escalação quando combinado. Controle-os com políticas de limite, negue ações sensíveis do IAM em contas de carga de trabalho, centralize a administração do IAM em uma conta de segurança, e alarme sobre mudanças de política por regras de eventos do CloudTrail. O endurecimento do root, a imposição de MFA para principais humanos, a remoção de credenciais não usadas e revisões trimestrais de acesso são controles básicos. O exame espera que respostas de privilégio mínimo nomeiem o mecanismo, a condição de delimitação e o ciclo de revisão, e não apenas repitam a frase.

## Como funciona na prática

Remova as chaves compartilhadas e reemita o acesso por conjuntos de permissões do Identity Center. O bloco de comandos simula uma política de principal antes de concedê-la, que é a ordem segura para mudanças de privilégio mínimo.

```bash
aws iam simulate-principal-policy \
  --policy-source-arn arn:aws:iam::111122223333:role/DeployOrders \
  --action-names dynamodb:PutItem,s3:PutObject \
  --resource-arns arn:aws:dynamodb:us-east-1:111122223333:table/orders,arn:aws:s3:::deploy-artifacts/orders/app.zip
```

Passo 1: inventarie todo usuário do IAM com chaves, toda chave do root, e toda confiança de função que permita principais externos amplos. Desative de imediato as chaves de usuários que saíram, e defina uma data de remoção para cada chave restante com um dono nomeado.

Passo 2: conecte o Identity Center ao provedor corporativo, imponha MFA no provedor, e defina conjuntos de permissões por função e conta, como DeveloperReadOnly em sandbox e Deployer em produção, sem administrador de console por padrão.

Passo 3: substitua chaves de cargas por funções. Anexe perfis de instância e funções de tarefa com políticas delimitadas às tabelas, buckets e filas exatas que a carga usa, depois exclua as chaves dos armazenamentos de configuração e rotacione qualquer credencial que já tenha sido compartilhada.

Passo 4: aplique um limite de permissões aos criadores delegados de funções, para que as funções criadas nunca excedam o limite. Ative os achados do Access Analyzer para acesso externo e permissões não usadas, e revise-os mensalmente com chamados de remoção, e não só relatórios.

### Comparação

| Tipo de identidade | Usar para | Vida da credencial |
| --- | --- | --- |
| Usuário root | Apenas tarefas reservadas da conta, com MFA | Sem chaves, apenas quebra-vidro guardado em cofre |
| Pessoa federada pelo Identity Center | Acesso da equipe entre contas | A sessão expira, MFA do provedor imposto |
| Sessão de função do IAM | Cargas em EC2, ECS, Lambda e sistemas CI | Credenciais temporárias rotacionadas automaticamente |
| Usuário do IAM com chaves | Exceção legada com dono e expiração | Longa duração, rotacione e monitore ou remova |

A tabela é o atalho de decisão desta lição. Releia o cenário confrontando-o com ela e nomeie a linha que corresponde à restrição declarada no chamado, e não a linha que parece mais familiar.

## Armadilhas comuns

- Compartilhar uma chave de administrador por projeto em uma wiki, o que sobrevive a mudanças de equipe e não pode ser atribuída.
- Permitir que criadores de funções anexem qualquer política, o que transforma a criação de função em criação de administrador.
- Guardar chaves de acesso em código, imagens de contêiner ou user data de instância.
- Conceder uma política ampla de função e nunca revisar os dados de último uso para podá-la.
- Federar o login, mas conceder um conjunto de permissões de administrador a todo grupo por padrão.

## Foco do exame

- Mantenha o usuário root sem chaves, protegido por MFA e reservado a tarefas de quebra-vidro.
- Federar pessoas pelo Identity Center com conjuntos de permissões por conta e função.
- Execute cargas em funções com credenciais temporárias e políticas de confiança delimitadas.
- Alcance o privilégio mínimo com Access Analyzer, condições, limites e ciclos de revisão.
- Controle ações de escalação em torno da criação de funções e da anexação de políticas.

## Resumo

- Pessoas se federam, cargas assumem funções, chaves são exceções.
- Credenciais temporárias expiram e limitam o dano de um vazamento.
- Conjuntos de permissões mapeiam funções de trabalho para contas centralmente.
- Limites impedem administradores delegados de cunhar direitos excessivos.
- Acesso não usado encontrado pelo Access Analyzer deve ser removido, e não arquivado.

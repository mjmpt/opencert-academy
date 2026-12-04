---
id: clf-l-2.3
exam: clf-c02
lang: pt-br
title: "Gestão de acesso: usuários, funções, políticas, usuário root e IAM Identity Center"
summary: "Quem pode fazer o quê em uma conta da AWS, por que o usuário root fica guardado, como funcionam políticas, funções e privilégio mínimo, e onde se encaixam o IAM Identity Center e o Secrets Manager."
---

## Cenário

Uma agência de marketing abriu sua conta da AWS há dois anos com o e-mail do fundador. Todos ainda entram como usuário root com uma senha compartilhada. A chave de acesso de um script de relatórios noturno está colada em um documento compartilhado, e um terceirizado que saiu em março ainda sabe a senha. Um cliente marcou uma revisão de segurança para o próximo mês. O novo gerente de TI recebe um chamado: "Corrija o acesso antes da revisão. Ninguém usa o root, todo mundo tem seu próprio login, e o script deixa de usar uma chave armazenada."

## O que você precisa saber

### O usuário root

O e-mail e a senha usados para criar a conta pertencem ao **usuário root**. Ele tem acesso completo a todos os serviços e recursos da conta, e as políticas do IAM na conta não conseguem limitá-lo. Por causa desse poder, a AWS recomenda:

- Proteger o usuário root com **MFA**. A AWS exige MFA para usuários root, mas você ainda precisa cadastrar e proteger o dispositivo.
- Não criar chaves de acesso para o usuário root.
- Usá-lo apenas para as tarefas que exigem root, e usar outras identidades para o trabalho diário.

Tarefas que exigem root incluem trocar o e-mail ou a senha do root, encerrar a conta, restaurar permissões quando o único administrador do IAM ficou bloqueado para fora, e editar uma política de bucket do S3 que nega todos os principais. A documentação do IAM mantém a lista completa.

### Blocos de construção do IAM

O **AWS Identity and Access Management (IAM)** controla quem pode fazer login (autenticação) e o que cada um pode fazer (autorização).

| Item | O que é | Para que usar |
|---|---|---|
| **Usuário do IAM** | Uma identidade com credenciais de longo prazo em uma conta | Casos raros que não podem usar federação ou funções |
| **Grupo do IAM** | Uma coleção de usuários que compartilham políticas | Conceder as mesmas permissões a vários usuários |
| **Função do IAM** | Uma identidade que alguém ou algo assume, com credenciais temporárias | Cargas de trabalho na AWS, acesso entre contas, colaboradores federados |
| **Política do IAM** | Um documento JSON que permite ou nega ações sobre recursos | Definir permissões |

### Como funcionam as políticas

Uma política tem instruções. Cada instrução tem um **Effect** (Allow ou Deny), **Actions** (como `s3:GetObject`), **Resources** (como um bucket) e **Conditions** opcionais. As requisições são negadas por padrão. Um Allow explícito concede acesso, e um Deny explícito sempre vence um Allow.

As **políticas gerenciadas pela AWS** são escritas e atualizadas pela AWS para funções de trabalho comuns. As **políticas gerenciadas pelo cliente** são suas e podem ser mais precisas. Comece com políticas gerenciadas para avançar, depois migre para políticas gerenciadas pelo cliente que concedam apenas o necessário.

### Boas práticas que a prova cobra

- **Privilégio mínimo**: conceda apenas as permissões que uma tarefa precisa e depois refine com base nos dados de acesso.
- **Credenciais temporárias**: as pessoas entram por federação, e as cargas de trabalho usam funções. Uma instância EC2 ou uma função Lambda recebe uma função do IAM em vez de uma chave de acesso armazenada.
- **MFA** para todo ser humano com acesso ao console, e principalmente para o root.
- **Remover o que não é usado**: usuários, funções, chaves e permissões. O IAM mostra informações de último uso para ajudar.
- **Usar condições** para acrescentar salvaguardas, como exigir MFA ou uma rede específica.

### IAM Identity Center

O **AWS IAM Identity Center** é a forma recomendada de dar acesso à força de trabalho a muitas contas e aplicações da AWS. Os usuários fazem login uma vez, usando o diretório do Identity Center ou um provedor de identidade externo, como o Microsoft Entra ID ou o Okta. Os **conjuntos de permissões** definem o que um usuário pode fazer em cada conta, e o Identity Center cria as funções correspondentes. Quando alguém sai, desativá-lo no provedor de identidade remove o acesso em todos os lugares.

### Segredos e chaves

O **AWS Secrets Manager** armazena segredos, como senhas de banco de dados e chaves de API, controla quem pode lê-los com o IAM e pode **girar** (rotacionar) esses segredos automaticamente. O **AWS Systems Manager Parameter Store** armazena valores de configuração e segredos mais simples. As aplicações buscam o segredo em tempo de execução, então ele nunca fica no código nem em um documento compartilhado.

### Comparando formas de dar acesso

| Necessidade | Melhor escolha |
|---|---|
| Acesso da equipe a várias contas com um único login | IAM Identity Center com conjuntos de permissões |
| Uma instância EC2 lendo do S3 | Função do IAM anexada à instância |
| Uma conta parceira lendo um bucket | Função do IAM entre contas ou política de bucket |
| Uma ferramenta de terceiros que não pode usar funções | Usuário do IAM com política restrita e chaves rotacionadas, como último recurso |

## Como funciona na prática

O gerente de TI planeja a correção como uma única mudança com quatro etapas.

```text
Mudança: limpeza de acesso à AWS (conta da agência 111122223333)

Etapa 1  Usuário root
         Trocar a senha, cadastrar o dispositivo MFA, apagar as chaves de acesso do root
         Guardar os dados de recuperação no cofre da empresa, não em um documento compartilhado
Etapa 2  Login da equipe
         Ativar o IAM Identity Center, conectar o provedor de identidade da empresa
         Conjuntos de permissões: AdminAccess (2 pessoas), PowerUser (devs), ReadOnly (gerentes de conta)
Etapa 3  Script de relatórios
         Mover o script para uma função Lambda com uma função do IAM
         Política da função: ler um bucket S3, gravar em um bucket de relatórios
         Apagar a chave de acesso antiga
Etapa 4  Revisão
         Relatório de credenciais do IAM, remover usuários e chaves não usados
```

### Uma política de privilégio mínimo para o script

```text
{
  "Version": "2012-10-17",
  "Statement": [
    {
      "Effect": "Allow",
      "Action": ["s3:GetObject"],
      "Resource": "arn:aws:s3:::agency-campaign-data/*"
    },
    {
      "Effect": "Allow",
      "Action": ["s3:PutObject"],
      "Resource": "arn:aws:s3:::agency-reports/*"
    }
  ]
}
```

A função pode ler um bucket e gravar em outro. Nada mais é permitido, porque tudo o que não está permitido é negado por padrão.

### Verificando o resultado

O painel do console do IAM mostra recomendações de segurança, como o MFA do root. Pela CLI:

```text
aws iam get-account-summary
aws iam generate-credential-report
aws iam get-credential-report
```

O resumo conta usuários, funções e dispositivos MFA. O relatório de credenciais lista cada usuário com a idade da senha e da chave e o último uso, e isso vai para o pacote de evidências do cliente.

## Armadilhas comuns

- **Usar o root no trabalho diário.** As políticas do IAM não conseguem limitar o root. Proteja-o com MFA e use-o apenas para tarefas exclusivas do root.
- **Guardar chaves de acesso em instâncias ou no código.** Anexe uma função e deixe a AWS entregar credenciais temporárias.
- **Conceder AdministratorAccess para andar mais rápido.** Comece com privilégio mínimo e adicione permissões quando surgir uma necessidade real.
- **Achar que um Allow vence um Deny.** Um Deny explícito sempre vence.
- **Criar usuários do IAM em todas as contas para cada pessoa.** Use o IAM Identity Center para login central em várias contas.

## Foco do exame

- Explique por que o usuário root deve ser protegido com MFA e reservado para tarefas exclusivas do root.
- Diferencie usuários, grupos, funções e políticas do IAM, e escolha uma função para cargas de trabalho.
- Aplique o privilégio mínimo e reconheça as regras de negação padrão e de negação explícita.
- Escolha o IAM Identity Center para o single sign-on da força de trabalho em várias contas.
- Escolha o Secrets Manager para armazenar e girar credenciais.

## Resumo

- O usuário root tem acesso total e ilimitado; proteja-o com MFA e evite o uso diário.
- Usuários, grupos, funções e políticas do IAM definem quem pode fazer o quê; as funções dão credenciais temporárias.
- As requisições são negadas por padrão, o Allow concede, e um Deny explícito sempre vence.
- O IAM Identity Center dá à equipe um único login para muitas contas, por meio de conjuntos de permissões.
- O Secrets Manager armazena e gira segredos para que eles nunca fiquem em código ou documentos.

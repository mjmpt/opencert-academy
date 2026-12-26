---
id: awsscs-l-028
exam: aws-security-specialty
exam_version: SCS-C03, in use beginning 2025-12-02
objective_ids:
- awsscs-iam-4.2
lang: pt-br
title: Restrinja o acesso delegado com limites, tags e política de sessão
summary: Escolha entre autorização baseada em função e baseada em atributos, use limites para delegar com segurança e investigue permissões excessivas.
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/IAM/latest/UserGuide/access_policies_boundaries.html
  title: Permissions boundaries for IAM entities
  checked: 2026-12-13
  expect:
  - maximum permissions
  - permissions boundary
- url: https://docs.aws.amazon.com/IAM/latest/UserGuide/access_iam-tags.html
  title: Control access to IAM resources using tags
  checked: 2026-12-13
  expect:
  - control access based on tags
  - aws:PrincipalTag
- url: https://docs.aws.amazon.com/IAM/latest/UserGuide/access_policies.html
  title: Policies and permissions in IAM
  checked: 2026-12-13
  expect:
  - session policies
  - do not grant permissions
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
Uma equipe regional de operações precisa criar funções de aplicação durante implantações. Uma revisão recente constatou que uma função delegada atribuiu acesso de administrador a uma função temporária usada por um prestador de serviços. O responsável pela segurança na nuvem precisa permitir que a equipe crie funções aprovadas e, ao mesmo tempo, garantir que nenhuma função criada por ela exceda o conjunto de serviços permitido pela plataforma.
:::

## O que você precisa saber

### O controle de acesso baseado em função e o controle baseado em atributos resolvem problemas de escala diferentes

O controle de acesso baseado em função (RBAC) atribui permissões a funções que representam tarefas profissionais ou cargas de trabalho. Uma função como `BillingReadOnly` é fácil de revisar porque sua finalidade é explícita. O RBAC é adequado quando o número de tarefas profissionais distintas é administrável e estável. A dificuldade surge quando cada projeto, ambiente ou locatário precisa de uma função separada. A duplicação de políticas aumenta, e a atribuição de funções passa a exigir gerenciamento ao longo do ciclo de vida.

O controle de acesso baseado em atributos (ABAC) usa atributos em condições de solicitação. No AWS IAM, tags em entidades principais e recursos podem expressar propriedade ou ambiente. Por exemplo, uma política pode comparar uma tag de entidade principal, como `project=alpha`, com uma tag de recurso que tenha a mesma chave. Isso pode permitir que uma função compartilhada acesse recursos com tags aprovadas correspondentes, em vez de criar uma função por projeto. As tags só são confiáveis quando as permissões para defini-las, alterá-las e removê-las são controladas. Um usuário que pode alterar a tag de autorização talvez consiga mudar a decisão de acesso.

RBAC e ABAC podem coexistir. Use uma função para representar a identidade de uma carga de trabalho e, em seguida, use tags de recursos e condições para limitar quais recursos essa carga de trabalho pode acessar. Controle as chaves de tag, defina os valores permitidos e monitore alterações nas tags relacionadas à autorização. Não dependa apenas da correspondência de tags se um agente não confiável puder fornecer a tag da entidade principal ou modificar a tag do recurso.

### Os limites tornam a delegação mais segura, mas não concedem acesso

Um limite de permissões é uma política gerenciada anexada a um usuário ou função do IAM. Ele define as permissões máximas que as políticas baseadas em identidade podem conceder a essa entidade. A função ainda precisa de uma política de identidade para conceder as ações específicas necessárias. Se um operador delegado puder criar funções e anexar políticas, um limite poderá restringir as permissões máximas dessas funções, desde que o operador não possa remover ou substituir o limite fora do processo aprovado.

Isso não torna automático o projeto do limite. Um limite com ações e recursos abrangentes define um teto amplo. Um limite que omite uma ação impede que uma política de identidade habilite essa ação. A interseção de permissões também é afetada por SCPs da organização e políticas de sessão. Negações explícitas continuam prevalecendo sobre permissões. Revise as permissões de anexação e alteração do limite junto com as permissões de `CreateRole`, `PutRolePolicy`, `AttachRolePolicy` e de gerenciamento de limites recebidas pelo operador delegado.

As políticas de sessão oferecem uma maneira específica para cada solicitação de restringir permissões ao criar uma função temporária ou sessão federada. Elas se intersectam com as permissões disponíveis para a identidade e não acrescentam concessões. Isso é útil quando uma função atende a várias tarefas, mas cada sessão deve ter um escopo menor. Uma política de sessão não compensa a ausência da concessão básica na função e não deve ser tratada como substituta duradoura de uma política de função revisada.

| Escolha de projeto | Use quando | Risco operacional a controlar |
|---|---|---|
| Funções RBAC separadas | As tarefas têm responsabilidades distintas e estáveis | Proliferação de funções e atribuições obsoletas |
| ABAC com tags | Muitos recursos compartilham atributos de propriedade | Alterações não autorizadas nas tags mudam o acesso |
| Limite de permissões | Uma equipe cria ou gerencia identidades dentro de um teto | Remoção do limite ou teto amplo demais |
| Política de sessão | Uma sessão temporária precisa de menos acesso que sua função | Parâmetros de sessão omitidos ou amplos demais |

### A análise de autorização deve acompanhar a solicitação real

Uma falha de autorização costuma ser uma negação implícita: nenhuma política aplicável concedeu a ação. Uma negação explícita é uma proibição direta e prevalece sobre uma permissão correspondente. Analise uma negação usando o ARN da entidade principal da solicitação, a ação, o ARN do recurso e as chaves de condição relevantes. Uma política que parece correta isoladamente talvez não se aplique porque a entidade principal é uma sessão de função, o ARN do recurso é diferente, uma chave de condição está ausente ou a solicitação segue outro caminho de rede.

O IAM Access Analyzer pode ajudar a identificar recursos compartilhados fora de uma conta ou organização e validar a estrutura das políticas e as descobertas de segurança. Revise a entidade principal, o recurso e o caminho de acesso da descoberta. Uma descoberta pode ser esperada, por exemplo, quando uma conta de serviço central precisa ler um bucket compartilhado. Registre o responsável pelo negócio e restrinja a política se o acesso exceder essa finalidade. O IAM Policy Simulator pode testar políticas de identidade selecionadas e valores de solicitação, mas o comportamento no ambiente ativo ainda precisa ser confirmado considerando todos os tipos de política aplicáveis.

## Como funciona na prática

Suponha que uma equipe de implantação precise criar funções de execução do Lambda limitadas às ações de aplicação aprovadas. A equipe da plataforma cria um limite gerenciado pelo cliente com o conjunto máximo de serviços, e a política de delegação exige esse limite sempre que a equipe cria uma função. A equipe anexa uma política de identidade mais restrita para a função específica. O limite não pode servir como atalho para a revisão de confiança: a política de confiança da nova função ainda deve especificar a entidade principal de serviço pretendida e restringir o contexto da carga de trabalho quando o serviço oferecer esse suporte.

O fluxo de implantação do operador deve falhar de forma segura se o limite estiver ausente. Uma revisão deve inspecionar tanto a política solicitada para a função quanto o limite anexado e, em seguida, avaliar a interseção entre eles. Também deve inspecionar as próprias permissões do operador: se ele puder editar o limite ou passar uma função mais privilegiada a um serviço, o teto pretendido poderá ser contornado na prática. Mantenha a administração do limite em uma função separada da plataforma.

Para acesso a dados de projetos, uma política de recursos pode exigir que uma tag da entidade principal corresponda à tag do recurso. A ideia principal é semelhante a este fragmento de condição:

```json
"Condition": {
  "StringEquals": {
    "aws:ResourceTag/project": "${aws:PrincipalTag/project}"
  }
}
```

Antes de usar uma variável de política, verifique se a ação e o recurso oferecem suporte às chaves de condição relevantes. Decida quem pode atribuir a tag `project` à entidade principal, quem pode marcar o recurso e se um objeto sem tag deve ficar inacessível. Teste um par correspondente, um par divergente, uma tag ausente e uma entidade principal de outro projeto. Isso testa tanto o acesso pretendido quanto os limites de negação.

Para uma concessão inesperada, comece pela descoberta do IAM Access Analyzer e confirme a política de recursos na conta proprietária. Determine se a entidade principal é uma conta, um ARN de função ou uma sessão específica. Remova entidades principais ou ações desnecessárias e adicione condições somente quando o chamador puder satisfazê-las de forma confiável e não puder falsificá-las. Em seguida, teste o acesso esperado e a negação esperada. Para uma negação inesperada, use os mesmos dados da solicitação e inspecione todas as proteções relevantes, em vez de adicionar uma política de administrador como atalho de diagnóstico.

Documente a decisão em um registro de autorização: responsável pela carga de trabalho, entidade principal confiável, ações permitidas, escopo do recurso, condições, limite, controles da organização e data da revisão. Inclua uma justificativa para recursos com curinga ou ações abrangentes. Para ABAC, especifique a autoridade sobre as tags e o vocabulário permitido. Isso ajuda os revisores a distinguir um compartilhamento intencional de um acesso externo acidental.

:::predict Verificação de evidências: A função de implantação de produção pode criar funções de aplicação, e uma revisão constatou que ela poderia anexar permissões de administrador. Qual proteção deve limitar as permissões das funções que ela cria?
Aplique um limite de permissões que restrinja o máximo de permissões disponíveis às funções delegadas e limite quais políticas e limites a função de implantação pode anexar. Confirme que o próprio limite não concede acesso e teste a função resultante com ações permitidas e proibidas.
:::

:::warning Armadilhas comuns
- **Tratar um limite de permissões como uma política de função.** Ele define o teto. Anexe uma concessão separada que dê à função apenas as ações da tarefa.
- **Permitir que operadores delegados alterem o teto.** Separe a criação rotineira de funções da elaboração dos limites e dos controles de anexação.
- **Confiar em tags mutáveis.** Proteja as ações de gravação de tags e teste valores ausentes, malformados e divergentes.
- **Usar uma função para cargas de trabalho sem relação entre si.** Uma política de sessão pode restringir uma sessão, mas necessidades distintas de confiança e ciclo de vida costumam exigir funções separadas.
- **Tratar uma descoberta do Access Analyzer como automaticamente maliciosa.** Confirme a entidade principal e a finalidade de negócio, depois restrinja ou documente o acesso.
- **Testar apenas o caso bem-sucedido.** Inclua testes negativos para outro projeto, uma tag ausente e uma ação fora do limite.
:::

:::exam-lens Foco no exame
- Selecione RBAC para responsabilidades estáveis e ABAC quando atributos confiáveis puderem ampliar a autorização com segurança.
- Explique por que a governança de tags faz parte de um projeto de segurança ABAC.
- Use um limite de permissões para restringir a criação delegada de funções, mantendo concessões de permissões separadas.
- Reconheça que políticas de sessão restringem permissões temporárias e não concedem acesso adicional.
- Investigue acesso não intencional com o Access Analyzer e falhas de autorização com simulação de políticas e revisão das políticas ativas.
:::

## Resumo

- RBAC agrupa o acesso por função profissional ou de carga de trabalho; ABAC avalia atributos confiáveis em condições de política.
- Proteja as tags de autorização porque alterá-las pode mudar o resultado do acesso.
- Um limite de permissões restringe concessões baseadas em identidade, mas não concede permissões por si só.
- Uma política de sessão restringe credenciais temporárias e se intersecta com as permissões existentes.
- Analise a solicitação precisa e o caminho das políticas antes de alterar uma política.
- Valide os casos permitidos e negados e mantenha a decisão de autorização disponível para revisão.

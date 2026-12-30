---
id: oci-l-4.1b
exam: oracle-1z0-1072-26
lang: pt-br
title: "Compartimentos da OCI: hierarquia, isolamento, movimentação de recursos e cotas"
summary: "Como os compartimentos da OCI organizam recursos em até seis níveis de profundidade entre regiões, oferecem suporte à movimentação de recursos e conexões entre compartimentos e impõem cotas de compartimento."
---

:::brief Incidente de custo e isolamento em ambiente sandbox
Três equipes de aplicativos implantaram instâncias Compute e bancos de dados de teste diretamente dentro do root compartment da tenancy. Uma equipe encerrou acidentalmente um banco de dados de desenvolvimento compartilhado e outra equipe iniciou shapes de GPU de alta memória em um projeto sandbox, esgotando o limite de serviço da tenancy antes que o escalonamento de produção pudesse ser executado. Você precisa de uma hierarquia de compartimentos que isole cada equipe, mova instâncias existentes para fora do root compartment sem reconstruí-las e limite o consumo de GPU e banco de dados nos compartimentos sandbox.
:::

## O que os compartimentos fazem e como o root compartment funciona

Um **compartment** (compartimento) é um contêiner lógico e global usado para organizar e isolar recursos de nuvem da OCI para controle de acesso, rastreamento de custos e imposição de cotas. Todo recurso da OCI que você cria (como uma instância Compute, VCN, sub-rede, Block Volume ou bucket do Object Storage) deve residir em **exatamente um compartimento**. Quando você abre o Console em qualquer região assinada, o seletor de compartimento filtra quais recursos você visualiza, embora o próprio objeto de compartimento abranja todas as regiões assinadas na tenancy.

Toda tenancy começa com um **root compartment**, nomeado com o nome da tenancy e compartilhando o OCID da tenancy. Membros do grupo `Administrators` têm permissões totais no root compartment e em todo subcompartimento abaixo dele. Implantar cargas de trabalho de aplicativos diretamente no root compartment dificulta a delegação de privilégio mínimo porque as políticas anexadas ao root compartment se propagam para baixo para todos os compartimentos filhos. A prática recomendada é reservar o root compartment para objetos de IAM de toda a tenancy, hubs de rede ou políticas de faturamento compartilhadas e colocar as cargas de trabalho em compartimentos filhos dedicados.

## Projetando uma hierarquia de compartimentos (até 6 níveis de profundidade)

A OCI permite aninhar compartimentos dentro de outros compartimentos **em até 6 níveis de profundidade** abaixo do root compartment. Uma estrutura lógica espelha a propriedade da sua organização, o ciclo de vida do ambiente ou o modelo de infraestrutura compartilhada, em vez de copiar um layout físico de região. Como os compartimentos são globais, você não precisa de compartimentos de nível superior separados por região, a menos que a propriedade regulatória ou administrativa difira por geografia.

```text
Root Compartment (Nível 0: Tenancy)
├── SharedServices (Nível 1)
│   ├── CoreNetwork (Nível 2)      <-- VCNs de hub, DRGs, FastConnect
│   └── SecurityLogging (Nível 2)  <-- Arquivos de auditoria, Vaults
├── Engineering (Nível 1)
│   ├── AppProd (Nível 2)          <-- Compute e DB de produção
│   ├── AppStage (Nível 2)
│   └── Sandbox (Nível 2)          <-- Cotas de compartimento rigorosas
└── Finance (Nível 1)
    └── Reporting (Nível 2)
```

Duas regras de nomenclatura costumam causar erros durante migrações. Primeiro, o nome de um compartimento deve ser **exclusivo dentro do seu compartimento pai imediato**, portanto `Engineering/Prod` e `Finance/Prod` podem coexistir sem problemas, enquanto dois compartimentos `Prod` sob `Engineering` não podem. Segundo, o nome de um compartimento não pode exceder 100 caracteres e pode conter apenas letras, números, pontos, hifens, sublinhados e sinais de mais.

:::predict Preveja antes de conferir: uma equipe de aplicativos deseja que suas instâncias Compute em `Engineering/AppProd` sejam anexadas a uma sub-rede localizada em `SharedServices/CoreNetwork`. Você precisa mover a sub-rede para `AppProd` primeiro?
Não. Recursos em compartimentos diferentes podem interagir além dos limites de compartimento. Desde que uma política de IAM conceda aos proprietários da instância (ou serviço) permissão `use` em `virtual-network-family` (ou `subnets`) em `CoreNetwork`, a instância em `AppProd` pode usar uma VNIC na sub-rede de `CoreNetwork`.
:::

## Movendo recursos, movendo compartimentos e excluindo com segurança

Para limpar o root compartment no incidente inicial sem reconstruir servidores em execução, você pode **mover recursos** e até **mover compartimentos inteiros** para um novo pai na hierarquia. A maioria dos recursos da OCI (incluindo instâncias Compute, VCNs, Block Volumes e buckets) oferece suporte à alteração de compartimento diretamente pelo Console ou pelo comando `change-compartment` do CLI.

Ao mover um recurso do Compartimento A para o Compartimento B, tenha três comportamentos operacionais em mente:

1. **As políticas mudam imediatamente**: Políticas que concedem acesso no Compartimento A deixam de se aplicar ao recurso movido; as políticas no Compartimento B (e nos ancestrais de B) passam a governar o recurso imediatamente. Verifique se a equipe proprietária possui permissões no Compartimento B antes de mover o recurso, ou ela perderá a visibilidade no Console.
2. **Dependências anexadas não se movem automaticamente**: Mover uma instância Compute **não** move seus Block Volumes anexados, volume de inicialização ou sub-rede de VCN. Se quiser tudo consolidado, mova cada recurso explicitamente ou verifique as permissões de política entre compartimentos.
3. **A exclusão de compartimentos exige que estejam vazios**: Você não pode excluir um compartimento que ainda contenha recursos ativos ou subcompartimentos. Mova ou encerre todos os recursos e compartimentos filhos primeiro. A exclusão de um compartimento é assíncrona e remove seu nome após a conclusão da limpeza.

Para mover uma instância Compute do root compartment para `AppProd` usando o OCI CLI:

```bash
# Mover uma instância Compute existente para o compartimento de destino
oci compute instance change-compartment \
  --instance-id "$INSTANCE_OCID" \
  --compartment-id "$APP_PROD_COMPARTMENT_OCID"

# Listar todos os subcompartimentos em toda a árvore a partir da raiz
oci iam compartment list \
  --compartment-id "$TENANCY_OCID" \
  --compartment-id-in-subtree true \
  --access-level ACCESSIBLE \
  --output table
```

Observe a flag `--compartment-id-in-subtree true`. Por padrão, `oci iam compartment list` retorna apenas os filhos diretos do `--compartment-id` especificado. Adicionar `--compartment-id-in-subtree true` percorre todos os níveis aninhados (até 6 níveis de profundidade), e `--access-level ACCESSIBLE` evita erros de autorização quando um usuário pode ver compartimentos filhos sem possuir `inspect` em todas as ramificações.

## Controlando gastos e capacidade com cotas de compartimento

Mesmo com isolamento limpo, um desenvolvedor com `manage instance-family` em `Sandbox` ainda poderia iniciar shapes de GPU caros ou consumir todo o **service limit** (limite de serviço) de núcleos de Compute da tenancy. **Service limits** são tetos de capacidade em toda a tenancy (ou por região / por AD) definidos pela Oracle. **Compartment quotas** (cotas de compartimento) são regras semelhantes a políticas gravadas por administradores da tenancy para reservar ou bloquear um subconjunto desses limites por compartimento.

Instruções de cota usam três verbos (`set`, `unset` e `zero`) e **devem ser criadas no root compartment** por um membro de `Administrators` (ou um grupo com `manage quotas` na tenancy):

- **`zero`**: Define a contagem permitida de um recurso no compartimento de destino como zero, bloqueando completamente a criação (por exemplo, bloqueando shapes de GPU ou Autonomous Databases em `Sandbox`).
- **`set`**: Estabelece um teto numérico rígido para um recurso no compartimento (por exemplo, limitando núcleos E5 padrão a 16 em `Sandbox`).
- **`unset`**: Remove uma restrição de cota específica para que o compartimento volte ao limite de serviço da tenancy (muitas vezes combinado com regras curinga `zero` para permitir apenas uma família de shapes específica).

```text
zero compute-core quotas in compartment Sandbox
unset compute-core quota standard-e5-core-count in compartment Sandbox
set compute-core quota standard-e5-core-count to 16 in compartment Sandbox where request.region = 'us-ashburn-1'
zero database quotas in compartment Sandbox
```

| Mecanismo de controle | Quem define | Escopo | O que acontece quando excedido |
|---|---|---|---|
| Service limits | Oracle (solicitar aumento via chamado de suporte no Console) | Tenancy, região ou availability domain | A API rejeita a criação de recursos em toda a tenancy |
| Compartment quotas | Administradores da tenancy (política na raiz) | Compartimento nomeado (e subcompartimentos, se herdado) | A API bloqueia a criação de recursos apenas nesse compartimento |
| Budgets | Administradores de gerenciamento de custos | Compartimento ou tag de rastreamento de custos | Envia e-mails/notificações de alerta; NÃO bloqueia o provisionamento |

Observe como **Budgets** e **Compartment Quotas** resolvem problemas diferentes. Um budget alerta você depois que o gasto ultrapassa um limite, enquanto uma compartment quota impede a chamada de API de provisionar shapes restritos ou exceder uma contagem de recursos desde o início.

:::warning Armadilhas de cota e hierarquia de compartimentos
- **As cotas não interrompem a cobrança de recursos existentes**: Adicionar uma cota `zero` impede **novas** criações. Recursos em execução existentes nesse compartimento permanecem ativos e continuam gerando cobranças até serem encerrados.
- **Esquecer a herança de compartimento para políticas**: Uma cota ou política de IAM anexada a um compartimento pai se aplica para baixo aos seus compartimentos filhos. Coloque cotas rigorosas de `Sandbox` no próprio compartimento `Sandbox`, não em `Engineering`, a menos que todos os subcompartimentos de `Engineering` compartilhem esse limite.
- **Usar budgets esperando limites rígidos**: Budgets emitem apenas alertas. Use cotas de compartimento quando precisar de um bloqueio técnico rígido contra a inicialização de shapes não aprovados.
:::

:::exam-lens Foco da prova: compartimentos e cotas (oci-4.1)
Na prova 1Z0-1072-26, lembre-se destas restrições exatas: (1) compartimentos são **globais** em todas as regiões assinadas e podem ser aninhados **até 6 níveis de profundidade** abaixo da raiz; (2) mover um recurso altera imediatamente suas políticas governantes para o compartimento de destino sem mover automaticamente volumes ou sub-redes anexadas; (3) **cotas de compartimento** (`set`, `unset`, `zero`) são gravadas no root compartment para impor limites rígidos de recursos, enquanto **budgets** enviam apenas alertas; e (4) um compartimento deve estar vazio de todos os recursos e subcompartimentos antes da exclusão.
:::

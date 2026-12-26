---
id: ghc-l-3.1
exam: github-copilot
exam_version: skills measured as of August 7, 2026
objective_ids:
- ghc-3.1
lang: pt-br
title: Tratamento, fluxo e compartilhamento de dados nos planos do Copilot
summary: Acompanhe como o GitHub Copilot transmite, armazena e retém prompts, contexto de código e histórico de sessões nos planos Individual,
  Business e Enterprise.
origin: ai-draft
sources:
- url: https://learn.microsoft.com/en-us/training/modules/introduction-prompt-engineering-with-github-copilot/4-github-copilot-data
  title: GitHub Copilot data (Microsoft Learn)
  checked: 2026-12-23
  expect:
  - depends on your copilot plan and settings
  - retention periods can change
- url: https://docs.github.com/en/copilot/concepts/security-governance-and-network-settings/session-data
  title: About GitHub Copilot session data (GitHub Docs)
  checked: 2026-12-18
  expect:
  - session-state
  - ephemeral environment
  - cloud sessions
- url: https://docs.github.com/en/copilot/get-started/plans
  title: Plans for GitHub Copilot (GitHub Docs)
  checked: 2026-12-18
  expect:
  - copilot free
  - copilot business
  - copilot enterprise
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
Durante uma revisão de proteção de dados em um prestador de serviços de saúde europeu, o Encarregado de Proteção de Dados faz três perguntas antes de aprovar o GitHub Copilot Business: o GitHub mantém trechos de código-fonte proprietário enviados pelo VS Code para treinar futuros foundation models? Por que as conversas do Copilot Chat no GitHub.com continuam visíveis por vários dias, enquanto as conclusões no IDE não ficam visíveis? E onde o Copilot CLI armazena os registros locais das sessões nos laptops dos desenvolvedores? Você precisa de um mapa claro do fluxo e da retenção de dados nos diferentes planos e interfaces.
:::

## O que você precisa saber

### Como os dados circulam e são compartilhados entre as interfaces do Copilot

Toda interação com o Copilot começa com transporte criptografado por **HTTPS**, do cliente (extensão do IDE, Copilot CLI, aplicativo Copilot, GitHub.com ou GitHub Mobile) para os serviços do Copilot gerenciados pelo GitHub e os endpoints hospedados de LLM. O que acontece com prompts, trechos de código e sugestões depois disso depende de dois fatores: **qual plano do Copilot** você tem e **qual interface** está usando.

- **Sugestões inline do IDE (Business e Enterprise)**. O GitHub não retém por padrão as entradas e saídas do IDE. A política prevê exceções de escopo e duração limitados para investigar violações confirmadas ou proteger o serviço.
- **IDE Chat, Copilot app e Copilot CLI (Business e Enterprise)**. O tratamento das entradas e saídas do serviço é independente do histórico local e dos dados de uso. Verifique cada forma de armazenamento separadamente.
- **GitHub.com e Mobile**. A retenção e o histórico dependem da interface, do plano, das configurações e do tipo de dado. Consulte o [GitHub Copilot Trust Center](https://copilot.github.trust.page/faq) antes de autorizar o uso.
- **Planos pessoais**. Verifique o plano e a configuração de dados. O GitHub pode usar interações do Free, Pro, Pro+ e Max no treinamento de IA, a menos que você desative essa opção. A política padrão exclui dados do Copilot Business e Enterprise do treinamento.

### Armazenamento de sessões local e na nuvem

Os fluxos de trabalho modernos do Copilot acompanham **dados de sessão** (prompts, respostas, chamadas de ferramentas e diffs de arquivos) para que os desenvolvedores possam retomar, bifurcar, retroceder ou inspecionar o trabalho entre tarefas:

- **Sessões locais do CLI e do aplicativo Copilot**: O Copilot CLI e o aplicativo GitHub Copilot gravam logs locais completos das sessões em `~/.copilot/session-state/`, junto com um armazenamento local SQLite que dá suporte a consultas do histórico de sessões e ao `/chronicle`. Extensões de chat do IDE armazenam o histórico local das conversas usando o armazenamento de workspace específico do editor. Por padrão, sessões locais do CLI/aplicativo podem ser sincronizadas com a conta GitHub do usuário para continuidade pessoal; a sincronização não compartilha sessões com outros usuários.
- **Sessões na nuvem do GitHub Actions**: Sessões na nuvem iniciadas por atribuição de issue ou menções a `@Copilot` em PRs são executadas em um **ambiente efêmero** hospedado pelo GitHub. Quando a tarefa termina, o ambiente de computação é destruído, enquanto o log da sessão continua visível no GitHub.com para usuários com acesso ao repositório.
- **Sessões na nuvem em cloud sandboxes**: Sessões interativas em cloud sandboxes são executadas em um ambiente isolado hospedado pelo GitHub, que mantém um snapshot de estado quando a sessão é interrompida para que você possa retomá-la com os arquivos intactos. Por padrão, sessões em cloud sandboxes não são compartilhadas.

### Telemetria e sinais de engajamento do usuário

Separadamente da retenção de prompts e código, o Copilot coleta telemetria operacional limitada (se uma sugestão foi aceita, editada ou descartada, métricas de latência e diagnósticos de erros) para medir confiabilidade e adoção. Os proprietários da organização controlam se os usuários veem os prompts **Opt in to user feedback collection** no Copilot Business e no Copilot Enterprise.

| Plano / interface | Retenção de prompts e sugestões (padrão) | Usados para treinar foundation models? | Modelo de persistência de sessão |
| --- | --- | --- | --- |
| Business / Enterprise: sugestões inline do IDE | Sem retenção padrão de entradas e saídas do serviço, com exceções limitadas | Não, segundo a política padrão | Verifique separadamente os dados locais do editor |
| Business / Enterprise: IDE Chat e CLI local | Sem retenção padrão de entradas e saídas do serviço, com exceções limitadas | Não, segundo a política padrão | Armazenamento local e recursos de sessão são independentes |
| Business / Enterprise: GitHub.com e Mobile | Depende do recurso e da política vigente | Não, segundo a política padrão | Confira o histórico na interface usada |
| Agente na nuvem no GitHub Actions | Log da sessão mantido na visualização do PR/sessão do repositório | Não | Runner efêmero destruído após a execução; compartilhado com quem tem acesso ao repositório |
| Individual (Free / Pro / Pro+ / Max) | Sujeita às configurações pessoais de privacidade | Configurável por meio da opção pessoal de desativação | IDE/CLI local e configurações da conta pessoal |

## Como funciona na prática

Antes da implantação, verifique e configure a postura de compartilhamento de dados e armazenamento de sessões nas configurações da organização e nas estações de trabalho dos desenvolvedores.

Primeiro, verifique os controles de dados organizacionais no GitHub.com:

1. Abra **Enterprise > AI controls** ou **Organization Settings > Copilot > Policies**.
2. Confirme que todos os desenvolvedores usam licenças provisionadas pelo **Copilot Business** ou pelo **Copilot Enterprise** (e bloqueie endpoints pessoais do Copilot no proxy/firewall corporativo se a política proibir contas pessoais em laptops gerenciados).
3. Mantenha **Opt in to user feedback collection** desativado se as regras de conformidade proibirem o envio de amostras explícitas de conversas com avaliações positivas/negativas, e mantenha **Editor preview features** desativado em equipes regulamentadas.

Em seguida, inspecione o armazenamento local de sessões e a configuração do CLI em uma estação de trabalho Linux ou macOS de um desenvolvedor:

```sh
# Inspect local Copilot CLI session-state directory and permissions
ls -la ~/.copilot/session-state/

# Verify which Copilot CLI configuration keys are set
copilot config
```

Terceiro, verifique a separação de endpoints nas redes corporativas. Como o Copilot separa endpoints por SKU, os administradores de rede podem consultar a referência da lista de permissões do Copilot e garantir que os firewalls corporativos encaminhem tráfego somente para licenças regidas por políticas empresariais, e não para contas pessoais.

:::predict Uma conclusão de código IDE de Business não é mantida por padrão segundo a política descrita, mas `~/.copilot/session-state/` contém registros locais da CLI e um log de sessão na nuvem baseado em Actions continua visível para leitores do repositório. Qual dessas observações contradiz a declaração de que os dados não são usados para treinamento?

**Resposta:** Nenhuma. O treinamento de modelos, a retenção de prompts pelo serviço, o armazenamento local de sessões e os logs de sessão na nuvem visíveis no repositório são categorias de dados distintas. Segundo a política padrão, os dados de Business e Enterprise não são usados para treinar modelos fundacionais, mas isso não significa que todos os registros de sessão estejam ausentes.
:::

```oca-lab
{
  "id": "ghc-l-3.1-session-retention-review",
  "type": "branch",
  "title": "Separe o treinamento de dados do armazenamento de sessões",
  "prompt": "Classifique cada registro fornecido por categoria de dados antes de responder à análise de privacidade.",
  "trademark": "Exercício ilustrativo de administração e fluxo de trabalho do GitHub Copilot com evidências sintéticas.",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "Uma pessoa usuária de Business tem uma conclusão IDE sem retenção padrão pelo serviço, um arquivo de sessão local da CLI em `~/.copilot/session-state/` e um log de sessão na nuvem baseado em GitHub Actions visível para leitores do repositório. O que a pessoa responsável pela análise deve declarar?",
      "choices": [
        {
          "label": "Os registros de sessão locais e do Actions comprovam que os dados de Business são usados para treinar modelos fundacionais.",
          "verdict": "avoid",
          "outcome": "A persistência da sessão e o treinamento de modelos são questões de dados diferentes; portanto, esses registros não comprovam uso para treinamento.",
          "explain": "Mantenha separados o treinamento, a retenção pelo serviço e os registros de sessão."
        },
        {
          "label": "Não existe registro de sessão porque as conclusões IDE não são mantidas por padrão.",
          "verdict": "avoid",
          "outcome": "Essa afirmação aplica incorretamente uma regra de retenção de conclusões IDE ao armazenamento local e na nuvem de sessões.",
          "explain": "Verifique a superfície e o tipo de registro de cada item."
        },
        {
          "label": "Os registros podem existir conforme as regras de armazenamento descritas e, ao mesmo tempo, os dados de Business e Enterprise permanecerem fora do treinamento segundo a política padrão.",
          "verdict": "best",
          "outcome": "Essa conclusão mantém a distinção indicada sem afirmar que todos os dados de sessão estão ausentes.",
          "explain": "A declaração de política diz respeito ao treinamento; a persistência local e na nuvem de sessões segue regras separadas.",
          "next": "second"
        }
      ]
    },
    "second": {
      "prompt": "O DPO pergunta se os prompts locais da CLI aparecerão no log de auditoria empresarial. O que a orientação de implantação deve dizer?",
      "choices": [
        {
          "label": "Pesquise o texto do prompt no log de auditoria e trate a ausência de resultados como prova de que não existe arquivo local.",
          "verdict": "avoid",
          "outcome": "O log de auditoria não captura prompts locais; por isso, uma pesquisa não determina se há arquivos de sessão na estação de trabalho.",
          "explain": "Use o local de armazenamento e os controles relevantes para a superfície."
        },
        {
          "label": "Abra o arquivo de sessão e cole seu conteúdo no chamado de auditoria.",
          "verdict": "avoid",
          "outcome": "O conteúdo da sessão pode conter prompts e código; copiá-lo para um chamado cria exposição desnecessária.",
          "explain": "Documente o local e os controles aplicáveis sem reproduzir conteúdo sensível da sessão."
        },
        {
          "label": "Não espere encontrar prompts locais da CLI nesse log de auditoria; verifique separadamente o armazenamento local de sessões e aplique os controles indicados para as estações de trabalho.",
          "verdict": "best",
          "outcome": "Isso corresponde à separação entre arquivos de sessão locais e eventos de auditoria empresariais.",
          "explain": "Logs de auditoria, estado local de sessões e histórico de sessões na nuvem são registros distintos."
        }
      ]
    }
  }
}
```

:::warning Armadilhas comuns
- **Aplicar a regra do IDE a todas as interfaces**. Confira o plano, o recurso e a categoria de dados antes de definir um prazo. Consulte a política vigente para histórico na Web e no celular.
- **Supor que os arquivos locais em `~/.copilot/session-state/` aparecem no log de auditoria empresarial**: Os arquivos locais de sessão do CLI e do IDE permanecem na estação de trabalho do desenvolvedor (ou no armazenamento pessoal sincronizado) e não aparecem no log de auditoria empresarial.
- **Permitir que desenvolvedores trabalhem com contas pessoais Copilot Free/Pro em repositórios da empresa**: Contas pessoais não herdam as garantias corporativas de não treinamento, as exclusões de conteúdo nem os bloqueios de políticas, a menos que sejam substituídas por licenças Business ou Enterprise.
- **Confundir sessões em cloud sandboxes com sessões do GitHub Actions**: Sessões na nuvem executadas pelo Actions são compartilhadas por padrão com colaboradores do repositório, enquanto sessões em cloud sandboxes não são compartilhadas por padrão.
- **Supor que a adesão a preview features mantém os mesmos SLAs de GA**: Preview features podem ter termos ou comportamentos diferentes; avalie-as antes de habilitá-las em toda a organização.
:::

:::exam-lens Foco do exame
- Distinga o tratamento padrão de entradas e saídas do IDE, das outras interfaces, do estado local da sessão e dos dados de uso em Business e Enterprise.
- Saiba que prompts e trechos de código do Business e do Enterprise **não** são usados para treinar os foundation models do GitHub e que assinantes do Individual controlam o compartilhamento nas configurações pessoais de desativação.
- Diferencie onde ficam os dados de sessão (`~/.copilot/session-state/` localmente, runners efêmeros do Actions ou cloud sandboxes retomáveis).
- Entenda por que a governança corporativa combina licenças Business/Enterprise com controles de rede/firewall para bloquear planos pessoais do Copilot não gerenciados.
:::

## Resumo

- Todo o tráfego do Copilot passa por HTTPS, enquanto as regras de retenção e treinamento dependem do nível do plano e da interface.
- A política padrão do GitHub exclui do treinamento os dados de Business e Enterprise. Verifique a retenção por recurso, interface e categoria de dados.
- Sessões locais do CLI/aplicativo armazenam registros em `~/.copilot/session-state/`, enquanto sessões na nuvem são executadas em ambientes efêmeros do Actions ou em sandboxes isolados retomáveis.
- Migrar desenvolvedores de licenças Individual para licenças Business/Enterprise garante privacidade corporativa e aplicação consistente de políticas.

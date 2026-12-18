---
id: ghc-l-3.1
exam: github-copilot
lang: pt-br
title: Tratamento, fluxo e compartilhamento de dados nos planos do Copilot
summary: Acompanhe como o GitHub Copilot transmite, armazena e retém prompts, contexto de código e histórico de sessões nos planos Individual, Business e Enterprise.
---

## Cenário

Durante uma revisão de proteção de dados em um prestador de serviços de saúde europeu, o Encarregado de Proteção de Dados faz três perguntas antes de aprovar o GitHub Copilot Business: o GitHub mantém trechos de código-fonte proprietário enviados pelo VS Code para treinar futuros foundation models? Por que as conversas do Copilot Chat no GitHub.com continuam visíveis por vários dias, enquanto as conclusões no IDE não ficam visíveis? E onde o Copilot CLI armazena os registros locais das sessões nos laptops dos desenvolvedores? Você precisa de um mapa claro do fluxo e da retenção de dados nos diferentes planos e interfaces.

## O que você precisa saber

### Como os dados circulam e são compartilhados entre as interfaces do Copilot

Toda interação com o Copilot começa com transporte criptografado por **HTTPS**, do cliente (extensão do IDE, Copilot CLI, aplicativo Copilot, GitHub.com ou GitHub Mobile) para os serviços do Copilot gerenciados pelo GitHub e os endpoints hospedados de LLM. O que acontece com prompts, trechos de código e sugestões depois disso depende de dois fatores: **qual plano do Copilot** você tem e **qual interface** está usando.

- **Sugestões de código inline no IDE**: No Copilot Business e no Copilot Enterprise (e para assinantes do Individual que desativam o compartilhamento de telemetria/treinamento), prompts e contexto de código usados para gerar conclusões inline são **descartados imediatamente** após o retorno da sugestão. Eles **nunca são usados para treinar os foundation models do GitHub**.
- **Copilot Chat no IDE e Copilot CLI (Business e Enterprise)**: Por padrão, no Copilot Business e no Copilot Enterprise, o GitHub **não retém** prompts nem respostas em seus servidores após a entrega da conclusão.
- **Copilot no GitHub.com e no GitHub Mobile**: Como as conversas de chat na Web e em dispositivos móveis persistem entre dispositivos e sessões, o GitHub retém prompts e sugestões por **até 28 dias**, por padrão, no Copilot Business e no Copilot Enterprise (sujeito às políticas da empresa e do Trust Center).
- **Planos Individual (Free, Student, Pro, Pro+, Max)**: Assinantes do Individual podem desativar, nas configurações pessoais do GitHub Copilot, o compartilhamento de prompts e trechos com o GitHub para aprimoramento de modelos. Quando um usuário Individual ingressa em uma organização com Copilot Business ou Copilot Enterprise, sua assinatura individual é cancelada, e as proteções organizacionais de tratamento de dados passam a reger automaticamente a licença dele.

### Armazenamento de sessões local e na nuvem

Os fluxos de trabalho modernos do Copilot acompanham **dados de sessão** (prompts, respostas, chamadas de ferramentas e diffs de arquivos) para que os desenvolvedores possam retomar, bifurcar, retroceder ou inspecionar o trabalho entre tarefas:

- **Sessões locais do CLI e do aplicativo Copilot**: O Copilot CLI e o aplicativo GitHub Copilot gravam logs locais completos das sessões em `~/.copilot/session-state/`, junto com um armazenamento local SQLite que dá suporte a consultas do histórico de sessões e ao `/chronicle`. Extensões de chat do IDE armazenam o histórico local das conversas usando o armazenamento de workspace específico do editor. Por padrão, sessões locais do CLI/aplicativo podem ser sincronizadas com a conta GitHub do usuário para continuidade pessoal; a sincronização não compartilha sessões com outros usuários.
- **Sessões na nuvem do GitHub Actions**: Sessões na nuvem iniciadas por atribuição de issue ou menções a `@Copilot` em PRs são executadas em um **ambiente efêmero** hospedado pelo GitHub. Quando a tarefa termina, o ambiente de computação é destruído, enquanto o log da sessão continua visível no GitHub.com para usuários com acesso ao repositório.
- **Sessões na nuvem em cloud sandboxes**: Sessões interativas em cloud sandboxes são executadas em um ambiente isolado hospedado pelo GitHub, que mantém um snapshot de estado quando a sessão é interrompida para que você possa retomá-la com os arquivos intactos. Por padrão, sessões em cloud sandboxes não são compartilhadas.

### Telemetria e sinais de engajamento do usuário

Separadamente da retenção de prompts e código, o Copilot coleta telemetria operacional limitada (se uma sugestão foi aceita, editada ou descartada, métricas de latência e diagnósticos de erros) para medir confiabilidade e adoção. Os proprietários da organização controlam se os usuários veem os prompts **Opt in to user feedback collection** no Copilot Business e no Copilot Enterprise.

| Plano / interface | Retenção de prompts e sugestões (padrão) | Usados para treinar foundation models? | Modelo de persistência de sessão |
| --- | --- | --- | --- |
| Business / Enterprise: sugestões inline do IDE | Descartadas imediatamente após a resposta | Não | Nenhum no servidor; efêmero na memória |
| Business / Enterprise: Chat no IDE e CLI local | Não retidos pelo GitHub por padrão | Não | Armazenamento local (`~/.copilot/session-state/` para CLI/aplicativo) |
| Business / Enterprise: GitHub.com e Mobile | Retidos por até `28` dias por padrão | Não | Histórico de sessões na nuvem ou snapshot de sandbox |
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

## Armadilhas comuns

- **Supor que as conclusões inline do IDE são armazenadas por 28 dias**: Sugestões inline são descartadas após serem retornadas; o período padrão de retenção de 28 dias se aplica ao histórico de chat do Copilot no GitHub.com e no GitHub Mobile para Business/Enterprise.
- **Supor que os arquivos locais em `~/.copilot/session-state/` aparecem no log de auditoria empresarial**: Os arquivos locais de sessão do CLI e do IDE permanecem na estação de trabalho do desenvolvedor (ou no armazenamento pessoal sincronizado) e não aparecem no log de auditoria empresarial.
- **Permitir que desenvolvedores trabalhem com contas pessoais Copilot Free/Pro em repositórios da empresa**: Contas pessoais não herdam as garantias corporativas de não treinamento, as exclusões de conteúdo nem os bloqueios de políticas, a menos que sejam substituídas por licenças Business ou Enterprise.
- **Confundir sessões em cloud sandboxes com sessões do GitHub Actions**: Sessões na nuvem executadas pelo Actions são compartilhadas por padrão com colaboradores do repositório, enquanto sessões em cloud sandboxes não são compartilhadas por padrão.
- **Supor que a adesão a preview features mantém os mesmos SLAs de GA**: Preview features podem ter termos ou comportamentos diferentes; avalie-as antes de habilitá-las em toda a organização.

## Foco do exame

- Compare a retenção de dados entre interfaces no **Copilot Business** e no **Copilot Enterprise**: sugestões do IDE descartadas imediatamente, Chat no IDE e CLI sem retenção por padrão, GitHub.com e Mobile retidos por até **28 dias** por padrão.
- Saiba que prompts e trechos de código do Business e do Enterprise **não** são usados para treinar os foundation models do GitHub e que assinantes do Individual controlam o compartilhamento nas configurações pessoais de desativação.
- Diferencie onde ficam os dados de sessão (`~/.copilot/session-state/` localmente, runners efêmeros do Actions ou cloud sandboxes retomáveis).
- Entenda por que a governança corporativa combina licenças Business/Enterprise com controles de rede/firewall para bloquear planos pessoais do Copilot não gerenciados.

## Resumo

- Todo o tráfego do Copilot passa por HTTPS, enquanto as regras de retenção e treinamento dependem do nível do plano e da interface.
- No Business e no Enterprise, conclusões do IDE são descartadas imediatamente, o chat do IDE/CLI não é retido pelo GitHub por padrão, e o chat na Web/dispositivos móveis é retido por até 28 dias por padrão, sem treinamento de foundation models.
- Sessões locais do CLI/aplicativo armazenam registros em `~/.copilot/session-state/`, enquanto sessões na nuvem são executadas em ambientes efêmeros do Actions ou em sandboxes isolados retomáveis.
- Migrar desenvolvedores de licenças Individual para licenças Business/Enterprise garante privacidade corporativa e aplicação consistente de políticas.

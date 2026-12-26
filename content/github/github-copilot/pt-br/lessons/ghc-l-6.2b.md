---
id: ghc-l-6.2b
exam: github-copilot
exam_version: skills measured as of August 7, 2026
objective_ids:
- ghc-6.2
lang: pt-br
title: Solução de problemas com sugestões, exclusões de conteúdo e problemas de rede
summary: Diagnostique e resolva sugestões ausentes do GitHub Copilot, exclusões de conteúdo inesperadas, clientes desatualizados, erros de proxy
  TLS e bloqueios de firewall.
origin: ai-draft
sources:
- url: https://docs.github.com/en/copilot/how-tos/troubleshoot-copilot/troubleshoot-common-issues
  title: Troubleshooting common issues with GitHub Copilot (GitHub Docs)
  checked: 2026-12-18
  expect:
  - diagonal line through it
  - older clients cannot communicate
  - status page
- url: https://docs.github.com/en/copilot/how-tos/troubleshoot-copilot/troubleshoot-network-errors
  title: Troubleshooting network errors for GitHub Copilot (GitHub Docs)
  checked: 2026-12-18
  expect:
  - copilot-proxy.githubusercontent.com/_ping
  - api.githubcopilot.com/_ping
  - --verbose
- url: https://docs.github.com/en/copilot/how-tos/troubleshoot-copilot/troubleshoot-firewall-settings
  title: Troubleshooting firewall settings for GitHub Copilot (GitHub Docs)
  checked: 2026-12-18
  expect:
  - firewall
  - allowlist
  - urls, ports, and protocols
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
Na manhã de segunda-feira, chegam três chamados urgentes ao suporte da plataforma: o Desenvolvedor A não vê conclusões inline em `config/billing.ts`, embora arquivos Python em outro repositório funcionem normalmente; o Desenvolvedor B não consegue conectar o Copilot Chat nem receber conclusões atrás da VPN corporativa; o Desenvolvedor C atualizou as exclusões de conteúdo do repositório há vinte minutos, mas uma pessoa da equipe ainda recebe conclusões em um arquivo excluído. Você precisa de um guia sistemático para solucionar problemas com sugestões, exclusões de conteúdo e conectividade de rede corporativa.
:::

## O que você precisa saber

### Diagnosticar sugestões ausentes e problemas no cliente

Quando as sugestões inline ou o Copilot Chat não aparecem, verifique os problemas na ordem, começando pelo estado do cliente local e avançando até a disponibilidade do serviço:

1. **Página de Status do GitHub**: antes de alterar as configurações locais, confira a página de Status do GitHub para verificar se há incidentes ativos que afetem o GitHub Copilot ou modelos de IA específicos.
2. **Versão da extensão e da IDE**: o GitHub atualiza as extensões do Copilot com frequência. **Clientes mais antigos não conseguem se comunicar com os servidores do GitHub Copilot**, então sempre confirme se a extensão está atualizada para a versão estável mais recente em todas as estações de trabalho.
3. **Desativação global ou por linguagem**: confira o ícone na barra de status inferior. Se as conclusões foram desativadas globalmente ou para a linguagem atual, como Markdown ou YAML, reative-as no menu do ícone de status.
4. **Autenticação na conta ou no GHE.com**: confirme que a pessoa está autenticada na conta que tem a licença do Copilot. Para Enterprise Managed Users em `*.ghe.com`, confirme também que as configurações do endpoint corporativo foram atualizadas antes da autenticação.
5. **Restrições de política da organização**: se o Chat ou o modo Agent estiver ausente, mas as conclusões inline funcionarem, verifique se uma política da organização ou da empresa desativou esse recurso ou essa interface da IDE.

### Solucionar problemas de exclusões de conteúdo

Comportamentos inesperados de exclusão se dividem em dois casos opostos:

- **As sugestões pararam de aparecer em determinados arquivos (bloqueio inesperado)**: observe o ícone de status do Copilot na IDE. Se o ícone tiver uma **linha diagonal sobre ele**, uma regra de exclusão de conteúdo corresponde ao arquivo atual ou uma regra de contexto aberto se aplica. Passe o cursor sobre o ícone para ler a dica que identifica se a exclusão foi acionada por uma regra do **repositório** ou da **organização**. Lembre-se de que arquivos excluídos também não podem fornecer contexto para sugestões em outros arquivos.
- **As exclusões de conteúdo não estão sendo aplicadas (o arquivo ainda recebe sugestões)**:
  1. Verifique o **escopo**: exclusões no nível do repositório se aplicam *somente a repositórios pertencentes à organização com o Copilot habilitado*, não a repositórios pessoais. Exclusões no nível da organização se aplicam somente a usuários que tenham uma licença dessa organização.
  2. Verifique o **suporte do cliente**: editores como Vim/Neovim e Azure Data Studio não aplicam exclusões de conteúdo, e versões antigas da extensão podem ignorar novas regras de exclusão.
  3. Verifique a **sintaxe do padrão e a propagação**: confira a sintaxe de caminho `fnmatch`, que não diferencia maiúsculas de minúsculas, por exemplo, `"/dir/**"` em vez de um padrão relativo não intencional, e aguarde a propagação ou reinicie a sessão da IDE.

### Resolver erros de proxy, firewall e certificado TLS

VPNs corporativas, proxies HTTP, firewalls que inspecionam TLS e filtros DNS frequentemente interrompem o tráfego do Copilot. O GitHub documenta endpoints de diagnóstico específicos para isolar a conectividade de conclusões da conectividade de Chat/Agent:

- **Teste do endpoint de conclusões inline**: `curl --verbose https://copilot-proxy.githubusercontent.com/_ping` (espera-se HTTP `200`).
- **Teste do endpoint do Copilot Chat**: `curl --verbose https://api.githubcopilot.com/_ping` (espera-se HTTP `200`).
- **Teste por meio de um proxy HTTP**: adicione `-x http://YOUR-PROXY-URL:PORT -i -L` a `curl --verbose` para verificar o roteamento e a autenticação do proxy.
- **Diagnóstico de problemas de revogação de certificado ou de CA corporativa**: se `curl` falhar com um erro de certificado ou revogação e funcionar somente ao testar com `--insecure`, a estação de trabalho ou a IDE não tem o certificado da CA raiz/intermediária do proxy corporativo no repositório de confiança. **Não deixe `--insecure` ou as verificações SSL desativadas em produção**; em vez disso, instale o certificado da CA da organização no repositório de confiança do sistema operacional/Node/IDE e confirme que as listas de permissões do firewall corporativo permitem as URLs, portas (HTTPS `443`) e protocolos necessários do GitHub Copilot.

| Sintoma | Causa mais provável | Comando de diagnóstico ou verificação na interface | Resolução |
| --- | --- | --- | --- |
| O ícone de status tem uma barra diagonal | O arquivo corresponde a uma exclusão de conteúdo do repositório ou da organização | Passe o cursor sobre o ícone de status para ver a dica | Esperado para conteúdo sensível; caso contrário, ajuste o padrão `fnmatch` nas configurações do GitHub |
| As exclusões são ignoradas no repositório | Repositório pessoal, IDE sem suporte (Neovim) ou padrão glob incorreto | Confira o proprietário do repositório, a matriz de IDEs e o padrão `fnmatch` | Mova o repositório para uma organização, use uma IDE compatível e corrija a sintaxe do caminho |
| A extensão não consegue se conectar em uma IDE antiga | Versão obsoleta da extensão Copilot | Confira a versão em Extensions / Plugins da IDE | Atualize a IDE e a extensão/plugin GitHub Copilot |
| As conclusões falham na VPN ou no proxy | `copilot-proxy.githubusercontent.com` bloqueado ou erro de autenticação do proxy | `curl --verbose https://copilot-proxy.githubusercontent.com/_ping` | Adicione as URLs/portas à lista de permissões ou configure o proxy HTTP `-x` na IDE |
| O Chat falha, mas as conclusões funcionam, ou ocorre um erro TLS | `api.githubcopilot.com` bloqueado ou CA do proxy não confiável | `curl --verbose https://api.githubcopilot.com/_ping` | Adicione o endpoint do Chat à lista de permissões e instale o certificado da CA raiz corporativa |

## Como funciona na prática

Percorra os três chamados do suporte usando uma sequência de diagnóstico repetível.

Para o **Desenvolvedor A** (sem conclusões em `config/billing.ts`):

1. Peça ao Desenvolvedor A que observe o ícone na barra de status inferior no VS Code ou JetBrains.
2. A pessoa informa que há uma **barra diagonal** sobre o ícone do Copilot; ao passar o cursor, aparece `Excluded by organization policy: *.ts` ou `*/config/**`.
3. Confirme com a pessoa responsável pela organização se `config/billing.ts` deve fazer parte da lista de exclusão. Se `config/billing.ts` contiver roteamento de aplicação sem dados sensíveis e `config/billing-keys.json` contiver segredos, restrinja a regra `fnmatch` da organização/do repositório de `"/config/**"` para `"/config/*-keys*"`.

Para o **Desenvolvedor B** (sem conexão atrás da VPN corporativa):

```sh
# 1. Test direct reachability to completions and chat ping endpoints
curl --verbose https://copilot-proxy.githubusercontent.com/_ping
curl --verbose https://api.githubcopilot.com/_ping

# 2. Test via the corporate HTTP proxy
curl --verbose -x http://proxy.corp.example.com:8080 -i -L https://copilot-proxy.githubusercontent.com/_ping
```

Se `curl` informar `unable to get local issuer certificate` ou uma falha de revogação de certificado:

1. Faça um teste temporário com `--insecure`, uma única vez, estritamente para confirmar se a falha é causada pela inspeção TLS, e não por um bloqueio do firewall.
2. Exporte o arquivo `.pem` da CA raiz do proxy corporativo e registre-o no repositório de confiança do sistema operacional do desenvolvedor e em `NODE_EXTRA_CA_CERTS`, se necessário para extensões baseadas em Node ou para o Copilot CLI. Depois, execute novamente `curl --verbose` *sem* `--insecure` até obter `HTTP/2 200`.
3. Colete os logs de diagnóstico da IDE (**Output > GitHub Copilot** no VS Code ou **Help > Show Log** no JetBrains) se for necessário encaminhar o caso para a equipe de rede corporativa ou para o Suporte do GitHub.

Para o **Desenvolvedor C** (a exclusão não está sendo aplicada): verifique se o repositório pertence à organização com o Copilot habilitado, e não a um fork pessoal; confirme que o desenvolvedor usa uma IDE compatível, e não Neovim; inspecione a sintaxe da regra `fnmatch`; e recarregue a janela da IDE.

### Diagnóstico guiado: isolar o endpoint com falha

Trate os dois endpoints ping documentados como testes separados. No cenário de suporte, as sugestões em linha funcionam, mas o Chat não. Uma resposta bem-sucedida de copilot-proxy.githubusercontent.com/_ping comprova o acesso apenas a esse endpoint testado; não comprova que api.githubcopilot.com/_ping esteja acessível pelo mesmo proxy, lista de permissões ou caminho TLS. Registre separadamente o status e o erro de certificado de cada comando, com horário e contexto de rede, antes de pedir à equipe de redes que altere uma regra.

Para Developer A, a barra diagonal e a dica de ferramenta são evidências mais fortes de uma exclusão do que a simples ausência de sugestões. Confirme se a regra identificada deveria se aplicar ao caminho e se o arquivo está no escopo. Para Developer C, diferencie propagação ou suporte do cliente de um padrão que não corresponde: verifique a propriedade do repositório, o suporte do editor, o padrão de caminho, a versão da extensão e recarregue antes de editar a exclusão. Essas verificações evitam remover um controle só para fazer as sugestões voltarem a aparecer para uma pessoa.

Se uma solicitação detalhada falhar na validação do certificado e só funcionar quando essa verificação estiver desativada, use esse resultado para identificar um problema de cadeia de confiança e encaminhá-lo. Não deixe o modo inseguro ou strict-SSL desativado como solução. Peça ao administrador de rede responsável o certificado de CA corporativa aprovado e confirme se o sistema operacional, IDE ou componente baseado em Node correspondente confia nele; depois, repita os testes dos endpoints com a validação normal. Remova credenciais e tokens dos registros compartilhados em tickets.

:::predict Evidência: Developer B recebe HTTP 200 de copilot-proxy.githubusercontent.com/_ping, mas api.githubcopilot.com/_ping informa um emissor não confiável e só funciona com a verificação insegura do certificado. O que isso demonstra e qual é a próxima etapa segura?
Isso demonstra que o endpoint de sugestões testado está acessível e que o Chat tem um problema de confiança de certificado nesse caminho. Não demonstra que seja seguro desativar a verificação. Peça à equipe de redes que corrija a configuração aprovada de confiança da CA e depois teste novamente o endpoint do Chat com a validação de certificado habilitada.
:::

:::warning Erros comuns
- **Desativar permanentemente a verificação SSL (`--insecure` ou `http.proxyStrictSSL: false`)**: deixar a validação TLS desativada expõe tokens OAuth e código-fonte proprietário à interceptação. Sempre instale o certificado da CA apropriado.
- **Testar somente a conectividade com `github.com` ao solucionar problemas do Copilot**: o Copilot usa endpoints dedicados (`copilot-proxy.githubusercontent.com` e `api.githubcopilot.com`); o funcionamento de `github.com` não comprova que as listas de permissões do firewall incluam os endpoints do Copilot.
- **Esperar que as exclusões de conteúdo funcionem em um fork pessoal de um repositório da organização**: ao fazer fork de um repositório da organização para um namespace pessoal, as exclusões de conteúdo no nível do repositório deixam de se aplicar.
- **Esquecer de atualizar extensões antigas da IDE antes de depurar**: versões desatualizadas da extensão perdem compatibilidade com o protocolo do servidor e geram erros de conexão enganosos.
- **Confundir a desativação de conclusões por linguagem com exclusões de conteúdo**: a desativação por linguagem desliga as conclusões para uma linguagem, por exemplo, para todos os arquivos `.md`, sem exibir a dica da barra diagonal de exclusão de conteúdo.
:::

:::exam-lens Foco do exame
- Reconheça a **barra diagonal** no ícone de status do Copilot da IDE e a dica como indicadores de uma **exclusão de conteúdo** ativa.
- Saiba por que as **exclusões de conteúdo** podem não se aplicar: repositório pessoal em vez de pertencente à organização, cliente sem suporte, como Vim/Neovim, padrão `fnmatch` incorreto ou extensão desatualizada.
- Lembre-se dos endpoints de diagnóstico **`https://copilot-proxy.githubusercontent.com/_ping`** (conclusões) e **`https://api.githubcopilot.com/_ping`** (Chat), e saiba como `curl --verbose` com as opções de proxy `-x` ajuda a isolar problemas de firewall, proxy e certificado TLS.
- Conheça as etapas iniciais de triagem para sugestões ausentes: página de Status do GitHub, atualização de extensões desatualizadas, verificação das opções por linguagem e confirmação das políticas da organização.
:::

## Resumo

- Sugestões ausentes do Copilot geralmente estão relacionadas a incidentes nos serviços do GitHub, extensões de IDE desatualizadas, opções por linguagem ou políticas da organização.
- Uma exclusão de conteúdo ativa é indicada por uma linha diagonal sobre o ícone de status da IDE, com uma dica que identifica a regra aplicável.
- As exclusões de conteúdo não se aplicam a repositórios pessoais nem a editores sem suporte, como Vim/Neovim, e exigem padrões `fnmatch` válidos que não diferenciem maiúsculas de minúsculas.
- Solucione problemas de proxy corporativo, firewall e inspeção TLS usando `curl --verbose` com `copilot-proxy.githubusercontent.com/_ping` e `api.githubcopilot.com/_ping`, além dos logs de diagnóstico da IDE.

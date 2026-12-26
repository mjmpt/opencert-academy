# Aviso de Privacidade: edição para navegador

Versão 2026-12-26. Este aviso cobre a edição para navegador da OpenCert Academy, a versão do site que funciona no seu navegador e guarda o seu progresso no seu próprio dispositivo.

> **Resumo.**
>
> - **Não há conta** nem login. Se você escolher um apelido, ele ficará apenas neste navegador.
> - Seu **progresso fica no seu navegador**, no seu dispositivo. Ele nunca é enviado para nós, e não temos como vê-lo.
> - **Sem anúncios, sem análise de uso, sem rastreamento, sem cookies, sem scripts de terceiros.**
> - O site é hospedado no **GitHub Pages**. Como qualquer serviço de hospedagem, o GitHub recebe seu endereço IP quando o navegador carrega uma página (seção 4).
> - Você pode **salvar, levar para outro lugar e apagar** seu progresso quando quiser, na página Meu progresso.

## 1. Quem mantém o site

A OpenCert Academy é um projeto de código aberto. O site é um conjunto de arquivos simples publicados a partir do repositório do projeto no GitHub. Não há servidor próprio, banco de dados nem sistema de contas por trás dele.

## 2. O que fica no seu dispositivo

O site guarda alguns itens no armazenamento do seu navegador. Eles ficam no seu dispositivo e nunca são enviados para nós nem para mais ninguém.

| Item | O que guarda | Por quanto tempo |
|---|---|---|
| `oca:progress` | As lições que você marcou como concluídas, seus simulados (questões exibidas, suas respostas, pontuação, datas), o último curso que você estudou e quando você salvou o último arquivo de backup. Planos de estudo, trilhas, histórico de revisão, laboratórios e projetos concluídos, favoritos e anotações | Até você apagar |
| `oca:labs` | Identificadores dos laboratórios concluídos e datas de conclusão | Até você apagar |
| `oca:sim:<id>` | Onde você parou em um simulado não terminado, para que recarregar a página não perca nada | Até você terminar o simulado, e no máximo 2 dias |
| `oca:nickname`, `oca:rail` | Apelido opcional e disposição do menu lateral | Até você apagar |
| `oca:theme`, `oca:lang` | A aparência e o idioma que você escolheu | Até você apagar |
| `oca:persist` | Se o navegador aceitou manter o armazenamento do site | Até você apagar |
| `oca:risk` | Que o aviso sobre o armazenamento já foi exibido nesta aba | Até você fechar a aba |
| `oca-pages`, `oca-assets` | Cópias de páginas, arquivos de questões, fontes e imagens, para que o site e os cursos salvos para uso offline abram sem internet | Até você apagar ou o site trocá-las por cópias mais novas |

O site pede ao navegador que mantenha esse armazenamento de forma permanente ("armazenamento persistente"). Quem decide é o navegador, que ainda pode apagá-lo, por exemplo em uma janela anônima ou quando você limpa os dados de navegação.

## 3. O arquivo de backup

Na página Meu progresso você pode salvar seu progresso em um arquivo (`opencert-progress-<data>.json`) e carregá-lo de novo em outro navegador ou dispositivo. O arquivo é criado pelo seu navegador e salvo onde você escolher. Ele nunca é enviado para lugar nenhum. Quem tiver o arquivo pode ler o seu progresso, então guarde-o como qualquer outro arquivo pessoal.

O arquivo inclui seus favoritos e suas anotações. Seu apelido e as respostas de um simulado em andamento ficam no navegador de origem.

## 4. Hospedagem: GitHub Pages

O site é servido pelo GitHub Pages, um serviço da GitHub, Inc. Quando o navegador pede uma página, o GitHub recebe a solicitação, incluindo seu endereço IP e o texto de user-agent do navegador. O GitHub informa que registra o endereço IP de quem visita sites do GitHub Pages por motivos de segurança. O GitHub trata esses dados conforme a própria declaração de privacidade (docs.github.com, "GitHub General Privacy Statement"). Nós não recebemos esses registros e não usamos nenhum serviço de análise de uso, do GitHub ou de qualquer outra empresa.

O service worker que faz o site funcionar offline só lê arquivos deste site. O site não carrega nada de outros domínios: fontes, imagens e scripts vêm todos do mesmo endereço.

## 5. Links e relatos de problemas

As lições têm links para a documentação dos fabricantes (por exemplo, páginas da Microsoft, AWS ou Cisco). Esses sites têm suas próprias políticas de privacidade.

Os links "Relatar um problema" abrem uma nova issue no repositório do projeto no GitHub, já com a questão ou a lição indicada. Nada é enviado até que você mesmo envie a issue, conectado à sua própria conta do GitHub. As issues são públicas: não inclua dados pessoais. Ali vale a declaração de privacidade do GitHub.

## 6. Dados que não coletamos

Não coletamos nem guardamos nenhum dado pessoal sobre você. Isso quer dizer: nenhuma conta, nenhum e-mail, nenhum endereço IP, nenhuma estatística de uso, nenhum cookie e nenhuma impressão digital do navegador. Não vendemos dados, não exibimos anúncios e não usamos seus dados para treinar modelos de inteligência artificial.

## 7. Suas escolhas e direitos

Como não temos nenhum dado pessoal seu, não há nada que possamos enviar, corrigir ou apagar. Tudo o que o site guarda está no seu dispositivo, sob o seu controle:

- **Ver e levar para outro lugar**: salve um arquivo de backup na página Meu progresso.
- **Apagar**: use "Limpar progresso" na página Meu progresso, ou apague os dados do site nas configurações do navegador.
- **Não perder**: salve um arquivo de backup com frequência. Limpar os dados do navegador apaga seu progresso de vez, a menos que você tenha um backup.

Para dados que o GitHub tenha sobre a sua visita, fale com o GitHub como indicado na declaração de privacidade dele. Você também pode procurar a autoridade de proteção de dados (no Brasil, a ANPD) a qualquer momento.

## 8. Crianças e adolescentes

Os cursos preparam para certificações profissionais de TI. O site não coleta dados de ninguém, de nenhuma idade.

## 9. Mudanças neste aviso

Se a edição para navegador passar a tratar dados de outra forma, atualizaremos este aviso antes. A versão no topo mostra qual aviso está em vigor.

## 10. Dúvidas

Envie dúvidas sobre este aviso no repositório do projeto no GitHub (o link "Relatar um problema" no rodapé de todas as páginas). As issues são públicas, então não inclua dados pessoais.

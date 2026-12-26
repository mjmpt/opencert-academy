---
id: ccst-l-6.2
exam: ccst-net
exam_version: objective domain PDF 'CCST Networking Objective Domain' (version and date not stated in the PDF)
objective_ids:
- ccst-6.2
lang: pt-br
title: Conceitos fundamentais de segurança
summary: Descrever a tríade CIA de confidencialidade, integridade e disponibilidade, AAA, MFA, criptografia, certificados, complexidade de senhas,
  repositórios de identidade e ameaças comuns.
origin: ai-draft
sources:
- url: https://www.rfc-editor.org/rfc/rfc8446.txt
  title: Transport Layer Security Protocol Version 1.3 (RFC 8446)
  checked: 2026-12-09
  expect:
  - Transport Layer Security
  - TLS 1.3
- url: https://www.rfc-editor.org/rfc/rfc4251.txt
  title: SSH Protocol Architecture (RFC 4251)
  checked: 2026-12-09
  expect:
  - Secure Shell
  - transport layer
- url: https://www.rfc-editor.org/rfc/rfc9110.txt
  title: HTTP Semantics (RFC 9110)
  checked: 2026-12-09
  expect:
  - Hypertext Transfer Protocol
  - HTTP semantics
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
Um funcionário clica em um link polido de fatura, um servidor rejeita um certificado válido e uma conta bloqueada redefine a senha três vezes em uma única manhã. Conceitos de segurança se entrelaçam em toda história de usuário. Confidencialidade, integridade e disponibilidade nomeiam o que significa proteção. Autenticação, autorização e contabilidade nomeiam a maquinaria de acesso. Criptografia e certificados carregam identidade e sigilo pelos cabos. Phishing, malware, spam e negação de serviço nomeiam as forças opostas. A fluência de nível básico significa traduzir o pânico do usuário para esses termos com calma e então encaminhar o incidente sem tocar nas evidências de maneira descuidada.
:::

## O que você precisa saber

### Objetivos da tríade CIA para cada decisão de controle

Confidencialidade significa que apenas partes autorizadas podem ler os dados. Criptografia, controle de acesso e segurança física servem à confidencialidade. Integridade significa que dados e sistemas permanecem exatos e inalterados, exceto por modificação autorizada. Hashing, assinaturas, controle de mudanças e backups servem à integridade. Disponibilidade significa que usuários autorizados conseguem alcançar sistemas quando necessário. Redundância, planejamento de capacidade, backups e resistência à negação de serviço servem à disponibilidade. Controles muitas vezes trocam objetivos entre si. O bloqueio agressivo de contas protege a confidencialidade e a integridade enquanto arrisca a disponibilidade durante ataques contra senhas. Questões de exame nomeiam o objetivo que um controle descrito atende primariamente.

Autenticação responde quem é você. Autorização responde o que você pode fazer após comprovar a identidade. Contabilidade registra o que foi feito para auditoria e cobrança. A tríade AAA estrutura sistemas de identidade desde servidores de login até controle de acesso à rede. Um login bem sucedido com acesso negado a arquivos é uma fronteira de autorização, não uma falha de autenticação. Os logs completam a tríade preservando evidências para investigações. Contabilidade ausente transforma incidentes em memórias sem respaldo.

Objetivos adicionais às vezes aparecem em listas estendidas, incluindo não repúdio por meio de assinaturas e auditabilidade por meio de logs. O escopo de nível básico concentra-se nos três da CIA e nos três do AAA. O enunciado dos cenários mapeia controles para objetivos: transferência criptografada de arquivos serve à confidencialidade em trânsito. Assinaturas digitais servem à integridade e ao não repúdio. Balanceamento de carga e backups servem à disponibilidade. Nomear o objetivo evita respostas vagas com termos de segurança misturados sem critério.

### Maquinaria de identidade: senhas, MFA, repositórios e certificados

Regras de complexidade de senha combinam comprimento, unicidade e resistência a adivinhações. A orientação moderna favorece frases-senha longas, triagem contra listas vazadas, limitação de taxa e controles de bloqueio ou atraso em vez de trocas rituais com símbolos que induzem reutilização. A autenticação multifator adiciona uma segunda classe de prova além do conhecimento, como um fator de posse por aplicativo autenticador ou token de hardware, um fator biométrico de inerência ou um sinal de localização em projetos baseados em risco. A MFA reduz o impacto do roubo de senhas e da reutilização em phishing, embora proxies de phishing em tempo real ainda capturem sessões e fluxos de cadastro precisem de proteção.

Repositórios de identidade armazenam contas e atributos. Repositórios locais vivem em um único dispositivo. Serviços de diretório centralizam muitos sistemas com replicação e política de grupo. Provedores de identidade em nuvem federam o login entre aplicações com protocolos de logon único. Cada repositório governa provisionamento, velocidade de desprovisionamento, política de senha e caminhos de recuperação. Contas órfãs de funcionários desligados são achados de auditoria em qualquer modelo. Redefinições pelo help desk seguem regras de comprovação de identidade porque a recuperação de conta é a porta de autenticação mais frágil na maioria das organizações.

Certificados vinculam chaves públicas a identidades por meio de autoridades certificadoras. Certificados TLS autenticam servidores web e criptografam sessões. Certificados de dispositivo autenticam o acesso à rede. Certificados de assinatura de código autenticam publicadores de software. Expiração, nomes errados, emissores não confiáveis e relógios dessincronizados produzem os avisos familiares no navegador. A saúde de certificados é higiene operacional com calendários de renovação e inventário. Algoritmos de criptografia se dividem em projetos simétricos para sigilo em massa com chaves compartilhadas e projetos assimétricos para troca de chaves e assinaturas. O TLS combina ambas as famílias na prática.

### Ameaças que a equipe realmente enfrenta

Mensagens de phishing personificam remetentes confiáveis para colher credenciais, pagamentos ou execução de malware. Spam é e-mail em massa não solicitado que transporta phishing e malware em escala. Iscas modernas usam faturas plausíveis, avisos de entrega, pedidos de documento compartilhado e personificação de executivos. Credenciais colhidas alimentam tomada de contas, regras de caixa postal e ondas internas de phishing. Caminhos de relato importam tanto quanto filtros. Botões de denúncia em um clique e cabeçalhos preservados aceleram derrubadas e alertas para outros usuários.

Malware abrange vírus, worms, cavalos de troia, ransomware, spyware e carregadores entregues por anexos, downloads, mídias removíveis e serviços explorados. O ransomware criptografa ou rouba dados para extorsão e converte falhas de disponibilidade e confidencialidade em pressão por pagamento. A defesa combina detecção em endpoints, aplicação de correções, menor privilégio, filtragem de e-mail, backups testados por restauração e segmentação de rede. Ataques de negação de serviço inundam largura de banda, serviços ou recursos de aplicação para destruir a disponibilidade. Inundações volumétricas miram enlaces. Ataques de protocolo e aplicação miram servidores e tabelas de estado.

Os primeiros movimentos em incidentes protegem pessoas e evidências. Desconecte um endpoint suspeito de comprometimento das redes alcançáveis sob orientação da política. Preserve telas, horários, endereços de remetentes e hashes de arquivos em vez de apagar com pressa. Redefina credenciais pelos fluxos aprovados quando o comprometimento for plausível. Escale para os responsáveis de segurança com fatos em linha do tempo. Ações apressadas do help desk que limpam logs destroem investigações. Cenários de exame valorizam contenção somada à preservação de evidências acima de consertos locais apressados.

## Como funciona na prática

Inspecione um caso suspeito de aviso de certificado no Windows verificando a saúde do relógio e os dados de endereço antes de culpar o servidor web.

```
Verificações de identidade no Windows
ipconfig /all
w32tm /query /status
ping -n 4 gateway-name

Evidências do aviso do navegador a registrar
Nome do certificado exibido
Emissor exibido
Datas de validade exibidas
Data e hora do relógio do dispositivo
```

Os dados de gateway e DNS fornecidos pelo DHCP validam o básico do endereçamento. O estado do relógio revela desvios que podem fazer um certificado válido parecer ainda não válido ou expirado. Os campos de texto do aviso identificam incompatibilidade de nome versus expiração versus falha de confiança. Cada veredicto direciona o trabalho de forma diferente: reparo do serviço de hora, renovação de certificado, correção de DNS ou escalonamento de segurança quando a personificação for plausível. A maquinaria de identidade fica visível por meio desses quatro campos.

| Conceito | Pergunta respondida | Exemplo de controle | Objetivo atendido |
| --- | --- | --- | --- |
| Autenticação | Quem é você | Senha mais MFA | Porta de confidencialidade |
| Autorização | O que você pode fazer | Permissões de grupo em compartilhamentos | Acesso de menor privilégio |
| Contabilidade | O que aconteceu | Logs centralizados com marcação de tempo | Evidência para investigação |
| Criptografia | Quem pode ler o conteúdo | TLS na porta 443 | Confidencialidade em trânsito |
| Certificados | De quem é esta chave | Identidade do servidor assinada por CA | Integridade e confiança |

### Responda a uma suspeita de exposição de credenciais

Classifique o evento com base no que se sabe, não no que o usuário teme. A senha digitada e a aprovação inesperada de MFA são evidências de que uma conta pode estar exposta. Elas não comprovam quais dados foram acessados nem se um programa malicioso foi executado. Registre o relato do usuário, o remetente e o horário da mensagem, o endereço da página se estiver disponível com segurança, a conta envolvida e o horário do evento de MFA. Preserve a mensagem e os cabeçalhos pertinentes conforme a política, para que a equipe de segurança possa investigar a isca e alertar outros usuários.

Contenha o incidente usando os controles de identidade aprovados. A equipe de segurança pode revogar sessões, redefinir ou trocar credenciais, confirmar o cadastro de MFA e verificar registros de autenticação e auditoria. Se um endpoint também puder estar comprometido, siga o procedimento de resposta a incidentes de endpoint e isole-o somente conforme as instruções da política. Não peça ao usuário que volte à página nem que encaminhe o link por um canal não aprovado. Uma simples redefinição de senha pelo suporte talvez não invalide sessões ativas nem remova uma regra maliciosa da caixa de correio. Por isso, o responsável pela identidade deve verificar o estado da conta após a contenção.

Explique no chamado os objetivos de segurança envolvidos. A confidencialidade pode estar em risco porque alguém talvez consiga ler os dados da conta. A integridade pode estar em risco se a conta puder alterar registros ou configurações de encaminhamento. A disponibilidade pode ser afetada se a conta for bloqueada ou se o acesso ao serviço for interrompido durante a resposta. Registre o que foi realmente verificado, inclusive a revogação de sessões e a atividade pertinente da conta, e o que continua desconhecido. Essa transferência baseada em evidências evita tanto uma reação insuficiente à exposição de credenciais quanto a afirmação exagerada de uma violação ainda não confirmada.

:::predict Um funcionário digitou uma senha em uma página suspeita de fatura e depois aprovou uma solicitação inesperada de MFA. O que o suporte deve fazer primeiro conforme o processo de incidentes?
Encaminhe o caso sem demora, preserve a mensagem e as evidências disponíveis e use o fluxo aprovado de resposta de identidade para revogar ou redefinir as credenciais expostas e revisar as sessões ativas. Não exclua a mensagem nem apague o dispositivo antes que a equipe de segurança preserve o que precisa. O evento pode afetar a confidencialidade e a integridade, enquanto a contenção rápida ajuda a proteger a disponibilidade e outras contas.
:::

```oca-lab
{
  "id": "ccst-net-credential-disclosure-response",
  "type": "branch",
  "title": "Contenha uma suspeita de exposição de credenciais e classifique as evidências",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "Um funcionário digitou uma senha em uma página suspeita de fatura e aprovou uma solicitação inesperada de MFA. O que o suporte deve fazer primeiro?",
      "choices": [
        {
          "label": "Preserve a mensagem e os horários dos eventos, encaminhe o caso e use o processo aprovado para revogar ou redefinir credenciais e revisar sessões.",
          "verdict": "best",
          "outcome": "O responsável pelo incidente pode conter a possível exposição da conta e preservar as evidências para investigação.",
          "explain": "A senha digitada e a aprovação de MFA justificam uma revisão imediata da identidade, mas não comprovam quais dados foram acessados. Preserve as evidências e verifique o estado da conta e das sessões após a contenção.",
          "next": "second"
        },
        {
          "label": "Peça ao usuário que exclua a mensagem e reinicie o dispositivo, depois aguarde outro relato.",
          "verdict": "avoid",
          "outcome": "Evidências úteis da mensagem podem ser perdidas enquanto a credencial exposta e qualquer sessão ativa continuam sem tratamento.",
          "explain": "Não destrua evidências nem presuma que reiniciar o dispositivo contém um incidente de identidade. Preserve a mensagem e encaminhe o caso pelo fluxo aprovado de resposta de identidade."
        }
      ]
    },
    "second": {
      "prompt": "O registro de autenticação mostra uma verificação de identidade bem-sucedida, mas ainda não há evidências de que o usuário abriu o compartilhamento financeiro. O que o responsável pela resposta deve concluir?",
      "choices": [
        {
          "label": "O login bem-sucedido comprova que os dados financeiros foram copiados; informe que o roubo de dados foi confirmado.",
          "verdict": "avoid",
          "outcome": "O relato exagera o que as evidências de autenticação disponíveis comprovam.",
          "explain": "Um evento de identidade bem-sucedido não registra acesso nem extração de arquivos. Revise as evidências de autorização e auditoria e identifique os fatos restantes como desconhecidos."
        },
        {
          "label": "A autenticação foi bem-sucedida; verifique os registros de autorização e auditoria antes de afirmar que houve acesso aos dados.",
          "verdict": "best",
          "outcome": "O registro do incidente diferencia a comprovação da identidade da permissão para ler o compartilhamento e das evidências de uso efetivo.",
          "explain": "A autenticação responde quem entrou. A autorização determina o que essa identidade pode acessar, e a contabilização registra o que aconteceu. Um login bem-sucedido, por si só, não comprova que um arquivo foi lido."
        }
      ]
    }
  }
}
```

### Registre a diferença entre impacto confirmado e suspeito

Um bom repasse separa um evento observado de suas possíveis consequências. O usuário relata que digitou uma senha e aprovou uma solicitação inesperada. O responsável pode confirmar a conta, a mensagem, o horário da solicitação e os eventos de autenticação, mas não deve afirmar que registros foram copiados sem evidências da fonte de auditoria pertinente. Marque o que foi preservado, quais ações de resposta foram concluídas, quem é responsável pela investigação e quando ocorrerá a próxima revisão. Essa precisão ajuda a equipe de segurança a tomar decisões e evita alarmar outros funcionários sem necessidade.

MFA é um segundo fator, não uma garantia de que toda solicitação seja legítima. O usuário que aprova uma solicitação inesperada deve relatá-la imediatamente, mesmo que o login pareça familiar. A equipe de identidade deve revisar sessões recentes e alterações na conta, inclusive configurações de encaminhamento ou recuperação quando esses registros estiverem disponíveis. Se for necessário redefinir uma credencial, use o processo de identidade aprovado e confirme que a sessão antiga perdeu o acesso. Não colete a senha do usuário nem peça que ele envie um código de uso único ao suporte. A equipe de atendimento nunca deve se tornar uma nova via de exposição de credenciais.

Após a contenção, expresse as evidências usando os termos CIA e AAA empregados no chamado. O login de uma conta é autenticação. O acesso a um arquivo específico é autorização. Um registro que mostra a abertura do arquivo é evidência de contabilização. A confidencialidade está em risco quando uma pessoa não autorizada pode ler informações; a integridade está em risco se ela puder alterá-las. A disponibilidade descreve se os usuários legítimos ainda conseguem usar o serviço. Manter essas distinções claras torna o relatório do incidente útil tanto para quem responde quanto para os auditores.

:::warning Armadilhas comuns
- Chamar todo problema de login de falha de autenticação quando a autorização negou o acesso.
- Tratar rituais de complexidade de senha como substitutos para MFA e triagem de vazamentos.
- Apagar uma mensagem suspeita antes que cabeçalhos e evidências sejam preservados.
- Culpar servidores por avisos de certificado causados por relógios desajustados no cliente.
- Relatar phishing encaminhando a isca sem usar o canal oficial de denúncia.
:::

:::exam-lens Foco no exame
- CIA nomeia objetivos de proteção. AAA nomeia a maquinaria de acesso.
- A MFA adiciona uma segunda classe de prova além das senhas.
- Repositórios de identidade centralizam contas, grupos e recuperação.
- Certificados vinculam chaves a nomes por meio de autoridades.
- Phishing, malware, spam e negação de serviço ameaçam objetivos diferentes.
:::

## Resumo

- Nomeie o objetivo antes de elogiar um controle.
- Autenticação, autorização e contabilidade falham separadamente.
- Fluxos de recuperação merecem o mesmo rigor que logins.
- Relatos de ameaças preservam evidências por projeto.
- Escale comprometimentos mantendo linha do tempo e artefatos intactos.

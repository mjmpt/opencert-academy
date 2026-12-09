---
id: ccst-l-6.2
exam: ccst-net
lang: pt-br
title: "Conceitos fundamentais de segurança"
summary: "Descrever a tríade CIA de confidencialidade, integridade e disponibilidade, AAA, MFA, criptografia, certificados, complexidade de senhas, repositórios de identidade e ameaças comuns."
---

## Cenário

Um funcionário clica em um link polido de fatura, um servidor rejeita um certificado válido e uma conta bloqueada redefine a senha três vezes em uma única manhã. Conceitos de segurança se entrelaçam em toda história de usuário. Confidencialidade, integridade e disponibilidade nomeiam o que significa proteção. Autenticação, autorização e contabilidade nomeiam a maquinaria de acesso. Criptografia e certificados carregam identidade e sigilo pelos cabos. Phishing, malware, spam e negação de serviço nomeiam as forças opostas. A fluência de nível básico significa traduzir o pânico do usuário para esses termos com calma e então encaminhar o incidente sem tocar nas evidências de maneira descuidada.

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
Windows identity checks
ipconfig /all
w32tm /query /status
ping -n 4 gateway-name

Browser warning evidence to record
Certificate name shown
Issuer shown
Validity dates shown
Device clock date and time
```

Os dados de gateway e DNS fornecidos pelo DHCP validam o básico do endereçamento. O estado do relógio revela desvios que podem fazer um certificado válido parecer ainda não válido ou expirado. Os campos de texto do aviso identificam incompatibilidade de nome versus expiração versus falha de confiança. Cada veredicto direciona o trabalho de forma diferente: reparo do serviço de hora, renovação de certificado, correção de DNS ou escalonamento de segurança quando a personificação for plausível. A maquinaria de identidade fica visível por meio desses quatro campos.

| Conceito | Pergunta respondida | Exemplo de controle | Objetivo atendido |
| --- | --- | --- | --- |
| Autenticação | Quem é você | Senha mais MFA | Porta de confidencialidade |
| Autorização | O que você pode fazer | Permissões de grupo em compartilhamentos | Acesso de menor privilégio |
| Contabilidade | O que aconteceu | Logs centralizados com marcação de tempo | Evidência para investigação |
| Criptografia | Quem pode ler o conteúdo | TLS na porta 443 | Confidencialidade em trânsito |
| Certificados | De quem é esta chave | Identidade do servidor assinada por CA | Integridade e confiança |

## Armadilhas comuns

- Chamar todo problema de login de falha de autenticação quando a autorização negou o acesso.
- Tratar rituais de complexidade de senha como substitutos para MFA e triagem de vazamentos.
- Apagar uma mensagem suspeita antes que cabeçalhos e evidências sejam preservados.
- Culpar servidores por avisos de certificado causados por relógios desajustados no cliente.
- Relatar phishing encaminhando a isca sem usar o canal oficial de denúncia.

## Foco no exame

- CIA nomeia objetivos de proteção. AAA nomeia a maquinaria de acesso.
- A MFA adiciona uma segunda classe de prova além das senhas.
- Repositórios de identidade centralizam contas, grupos e recuperação.
- Certificados vinculam chaves a nomes por meio de autoridades.
- Phishing, malware, spam e negação de serviço ameaçam objetivos diferentes.

## Resumo

- Nomeie o objetivo antes de elogiar um controle.
- Autenticação, autorização e contabilidade falham separadamente.
- Fluxos de recuperação merecem o mesmo rigor que logins.
- Relatos de ameaças preservam evidências por projeto.
- Escale comprometimentos mantendo linha do tempo e artefatos intactos.

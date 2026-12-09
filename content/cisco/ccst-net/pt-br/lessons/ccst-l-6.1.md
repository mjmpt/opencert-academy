---
id: ccst-l-6.1
exam: ccst-net
lang: pt-br
title: "Como os firewalls filtram tráfego"
summary: "Descrever como firewalls operam para filtrar tráfego usando regras de negação e permissão, portas e protocolos bloqueados e inspeção com estado."
---

## Cenário

Uma filial consegue navegar em sites de fabricantes e receber e-mails, porém um técnico não consegue abrir o compartilhamento do servidor de arquivos e uma varredura da internet relata um host silencioso. Um único firewall explica todos os três comportamentos por meio de listas de permissões e negações aplicadas a endereços, portas e protocolos. Firewalls são motores de política posicionados nos caminhos. Entender a ordem das regras, o tratamento de retorno com estado e portas comumente bloqueadas transforma conectividade parcial misteriosa em uma conversa legível sobre políticas. Profissionais de nível básico raramente escrevem regras de produção, mas todo chamado precisa de evidências de firewall coletadas com clareza.

## O que você precisa saber

### Regras, ordem e postura padrão

Um firewall avalia pacotes ou fluxos contra uma lista ordenada de regras. Cada regra combina condições como endereços de origem e destino, portas, protocolos, aplicações, janelas de horário e identidade de usuário em plataformas modernas. A primeira regra correspondente decide entre permitir ou negar, a menos que regras posteriores de log também disparem. Uma negação implícita ao final recusa tudo o que não foi correspondido. Regras explícitas de negação colocadas antes de permissões podem sombrear liberações pretendidas, um erro clássico de configuração em que uma negação ampla vence silenciosamente uma permissão restrita escrita abaixo dela.

O desenho de regras segue o menor privilégio. Permita apenas fluxos necessários entre zonas nomeadas para serviços nomeados. Registre negações em log no perímetro durante incidentes. Revise regras em busca de objetos sem uso e permissões amplas do tipo any to any acumuladas durante emergências. Registros de mudança especificam propósito de negócio, responsável e expiração para aberturas temporárias. Regras sombreadas, objetos sobrepostos e permissões de teste esquecidas são itens básicos de auditoria. A evidência de nível básico inclui números de regra quando o administrador de firewall pergunta, nunca portas adivinhadas apresentadas como fatos.

Zonas descrevem níveis de confiança. Interfaces voltadas para a internet ficam em zonas não confiáveis. LANs de usuários ficam em zonas internas. Segmentos de servidores ficam em zonas protegidas com permissões mais restritas. Redes de gerenciamento ficam novamente separadas. Um pacote que cruza zonas encontra a política. Um pacote dentro de uma única zona em um único switch não encontra firewall algum. Culpar um firewall, portanto, exige conhecimento do caminho. Tráfego intra VLAN que nunca cruza uma fronteira roteada não pode ser uma decisão de firewall.

### Portas, protocolos e tráfego de retorno com estado

Portas de transporte identificam serviços. Bloquear a porta TCP 25 de saída interrompe o envio direto de e-mail a partir de estações de trabalho enquanto o tráfego de navegador na porta 443 flui. Bloquear a porta TCP 3389 de entrada barra tentativas de RDP vindas da internet enquanto o RDP transportado dentro do túnel VPN funciona. Bloqueios de protocolo vão além das portas. Números de protocolo IPsec, tipos de ICMP e tráfego encapsulado ESP ou AH exigem tratamento explícito em projetos mais antigos. VPNs baseadas em UDP e mídia de voz sofrem quando apenas hábitos de TCP moldam o conjunto de regras.

Firewalls com estado acompanham as conversas. Uma requisição de saída permitida cria estado que admite pacotes de resposta correspondentes ao fluxo, mesmo que nenhuma regra de entrada abra o servidor. Pacotes de entrada não solicitados sem estado encontram a negação implícita e desaparecem. O estado de NAT frequentemente convive ao lado do estado de firewall em dispositivos de borda. O comportamento com estado explica ilusões de segurança em redes domésticas e a necessidade de encaminhamento de porta ou VPN para serviços de entrada. Filtros de pacotes sem estado encaminham cada pacote com base apenas em seus próprios cabeçalhos e têm dificuldade com a política de tráfego de retorno.

Firewalls de camada de aplicação e plataformas de próxima geração inspecionam cargas úteis mais profundas, identidades e sinais de ameaça. Eles podem permitir a porta 443 apenas para categorias web aprovadas, aplicar assinaturas de prevenção contra intrusões e registrar identidade do usuário a partir da integração com diretório. A profundidade aumenta o poder da política e o risco de falso positivo. A interpretação de nível básico ainda começa com endereços, portas, direção e ordem das regras antes dos veredictos de aplicação. A maioria das histórias de conectividade parcial se resolve nessa camada superficial.

### Lendo evidências de bloqueio sem superstição

Os sintomas se separam por serviço. Uma aplicação falha enquanto outras passam sugere política de porta ou protocolo. Tudo o que é remoto falha enquanto o tráfego local funciona sugere política de gateway, túnel ou caminho a montante. Falha de resolução de nomes com sucesso por endereço sugere política de porta DNS ou de resolvedor. Silêncio de ping com serviços funcionando sugere filtragem intencional de ICMP. Cada padrão direciona o chamado ao administrador de firewall com tuplas precisas de fluxo: origem, destino, protocolo, porta, direção e horário.

Logs vencem opiniões. Logs de sessão de firewall registram permissões e negações com identificadores de regra. Uma linha de log de negação citando a regra exata encerra discussões sobre qual dispositivo bloqueou um fluxo. A ausência de qualquer linha de log para um fluxo sugere que o caminho nunca atravessou aquele firewall. Logs de tradução NAT acrescentam evidências de mapeamento de endereços nas bordas. A sincronização de relógios entre dispositivos torna possível correlacionar logs no tempo. Cole tuplas e marcações de tempo na íntegra nos escalonamentos.

Permissões temporárias de teste seguem disciplina de mudança. Abra o fluxo mais restrito pela menor janela com um responsável e data de expiração. Teste novamente o fluxo original. Remova a permissão e confirme a remoção nos logs. Aberturas permanentes de tudo para tudo instaladas durante quedas retornam como vulnerabilidades de amanhã quando ninguém assume sua remoção. Respostas de exame valorizam regras restritas, registradas em log e com expiração acima de buracos amplos e permanentes em todo cenário que ofereça escolha.

## Como funciona na prática

Comprove o comportamento das regras com testes limitados de eco e testes de serviço a partir do Windows. O silêncio de eco ao lado de tráfego web funcionando demonstra política de ICMP, e não morte do servidor.

```
Windows flow tests
ping 192.168.20.1
ping 10.30.5.25
nslookup fileserver

Flow tuple for escalation
Source PC 192.168.20.44 to server 10.30.5.25
TCP destination port 445 at incident time
Result: timeout, gateway replies normal
Request: firewall log line for tuple
```

O sucesso do eco para o gateway comprova o caminho local. O silêncio de eco remoto é evidência fraca sob tradições de filtragem de ICMP. A tupla de escalonamento nomeia protocolo e porta para que os logs possam confirmar uma negação ou ausência de roteamento. O sucesso do nslookup elimina o DNS das suspeitas. O novo teste no navegador ou no compartilhamento após uma permissão registrada fecha o ciclo. A ordem das evidências respeita cada camada que o firewall possa ocupar.

| Elemento da regra | Exemplo | Efeito | Pista no chamado |
| --- | --- | --- | --- |
| Permitir fluxo restrito | LAN para servidor TCP 445 | Serviço nomeado abre | Funciona após mudança registrada |
| Negar antes de permitir | Negação ampla sombreia liberação restrita | Fluxo pretendido segue bloqueado | Número da regra nos logs |
| Negação implícita | Nenhuma correspondência ao fim da lista | Entrada não solicitada é descartada | Estado cobre apenas respostas |
| Cruzamento de zona | Internet para segmento de servidores | Política se aplica na fronteira | Fluxo intra VLAN fica isento |

## Armadilhas comuns

- Culpar um firewall por tráfego intra VLAN que nunca o atravessa.
- Abrir permissões de qualquer origem para qualquer destino durante quedas sem expiração.
- Ler o silêncio do ping como falha total do caminho.
- Escrever negações amplas acima de permissões restritas e caçar fantasmas.
- Escalar sem a tupla de origem, destino, protocolo e porta.

## Foco no exame

- A primeira correspondência vence em listas ordenadas de regras.
- A negação implícita encerra o tráfego não correspondido.
- Firewalls com estado admitem respostas a fluxos permitidos.
- Portas nomeiam serviços nas tuplas de política.
- Zonas definem onde a política se aplica.

## Resumo

- Falhas parciais geralmente significam permissões parciais.
- Linhas de log identificam regras decisivas pelo número.
- Permissões de teste restritas e com expiração superam furos permanentes.
- O silêncio de ICMP é uma evidência compatível com política.
- Tuplas e marcações de tempo tornam escalonamentos acionáveis.

<p align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="docs/assets/byx-logo-dark.svg">
    <img src="docs/assets/byx-logo-light.svg" alt="BYX" width="220">
  </picture>
</p>

# Blockchain BYX

[English](README.md) · **Português (Brasil)**

[![ci](https://github.com/buynnex-corp/byx/actions/workflows/ci.yml/badge.svg)](https://github.com/buynnex-corp/byx/actions/workflows/ci.yml) [![Licença](https://img.shields.io/badge/license-Apache--2.0-blue)](LICENSE)

O `byxd` é o nó da BYX, uma blockchain própria com moeda nativa, em desenvolvimento para o comércio. Usa Cosmos SDK e CometBFT.

**Estágio: pré-lançamento, em desenvolvimento.** Não há rede pública, não há moeda disponível para ninguém e não há data, preço ou listagem em corretora confirmados. Este código serve para ler, compilar e testar.

[Documentação](https://buynnex.org/docs/) · [Whitepaper](https://buynnex.org/whitepaper/) · [Estado do projeto](https://buynnex.org/docs/estado/) · [Primeiros passos](#primeiros-passos)

## O problema

Uma compra dura mais do que o pagamento. O comprador pode precisar comprovar uma entrega, pedir uma segunda via ou saber se uma devolução já gerou estorno. Hoje essas respostas estão espalhadas entre conversas, extratos e sistemas de loja.

- **A moeda.** A BYX é a moeda nativa planejada para a rede. Usá-la deve ser opcional.
- **A rede.** Uma cadeia própria, para permitir que o comprador que guardou o comprovante verifique origem, integridade e situação mesmo se a loja estiver indisponível.
- **O Proof.** O BYX Proof é a primeira aplicação e está em teste. A proposta é organizar comprovantes e registrar quem declarou ou confirmou cada acontecimento. O comprador deve poder receber e consultar o comprovante de graça, também quando paga por Pix ou cartão.

### Um exemplo fictício: Ateliê Aurora

Uma loja vende três itens e depois recebe um de volta. Três tipos de afirmação precisam ficar separados:

| Afirmação | Quem pode fazer | O que ela não prova |
| --- | --- | --- |
| Declaração da loja: "vendi estes três itens" | A loja | Que alguém pagou |
| Confirmação de pagamento: "recebi este valor" | O banco ou a operadora do cartão | Que a mercadoria foi entregue |
| Estorno: "este valor foi devolvido" | A operadora, depois de a loja registrar a devolução | Não apaga a venda original |

Isso descreve o comportamento pretendido do produto. A cadeia deste repositório não processa pagamentos de banco ou cartão e não tem um evento de estorno: veja [Arquitetura](docs/architecture.md) (em inglês). Há uma [demonstração pública com dados fictícios](https://buynnex.org/#demonstracao) no site.

## O que há neste repositório

**Implementado no código, coberto por testes unitários** (isso não é evidência de um serviço público em funcionamento):

| Módulo | O que faz |
| --- | --- |
| [`x/proof`](x/proof) | Registro de emissores e chaves, atestações de emissores, ancoragem de lotes de credenciais por raiz de Merkle, referências a listas de situação |
| [`x/payments`](x/payments) | Cobranças na moeda nativa: criar, pagar, cancelar, com proteção contra duplicidade |
| [`x/certificados`](x/certificados) | Certificados de produto: emitir, transferir, registrar serviços, revogar |
| [`x/lojas`](x/lojas) | Cadastro de lojas, registro de vendas, limites, e cashback e faucet de desenvolvimento (ambos desligados por padrão) |
| [`x/exchange`](x/exchange) | Livro de ofertas limitadas na rede, com prioridade de preço e tempo |
| [`x/feesplit`](x/feesplit) | Divide as taxas de transação entre destinos |

**Fora deste repositório:** o emissor e o verificador de credenciais do BYX Proof (protótipo), carteiras e aplicativos, o site do projeto, integrações de pagamento e qualquer serviço comercial da Buynnex.

**Planejado, não implementado:** rede pública; BYX Passport (ficha opcional de inspeções e reparos); BYX Connect (integração com sistemas de loja existentes).

## Como as peças se ligam

Linhas cheias estão neste repositório. Linhas tracejadas são propostas de arquitetura ou software que fica fora dele.

```mermaid
flowchart TB
  app["Aplicativo da loja ou do comprador"]:::outside -. transação assinada .-> rpc["RPC / REST / gRPC"]
  rpc --> consensus["Consenso CometBFT"]
  consensus --> modules["Módulos do byxd"]
  modules --> state[("Estado da cadeia")]
  issuer["Emissor Proof assina um comprovante"]:::outside -. raiz de Merkle de um lote .-> rpc
  issuer -. arquivo do comprovante .-> buyer["Comprador guarda o arquivo"]:::outside
  buyer -. verificador confere o arquivo com o estado .-> rpc
  classDef outside stroke-dasharray: 5 5
```

## Primeiros passos

### Pré-requisitos

- Git.
- Go 1.21 ou mais novo. O [`go.mod`](go.mod) fixa a ferramenta `go1.26.12`, que o Go baixa sozinho, a menos que `GOTOOLCHAIN=local` esteja definido.
- Rede na primeira vez, para baixar os módulos Go.

Verificado em macOS 26.5 (Intel, `amd64`) e Linux (Debian, `amd64`), e na integração contínua em Ubuntu 24.04 (`amd64`) e macOS 15 (Apple Silicon). Linux em `arm64` compila por compilação cruzada, mas os testes não foram executados nele.

### Compilar

```bash
git clone https://github.com/buynnex-corp/byx.git
```

Depois, na raiz do seu clone:

```bash
make build
```

```bash
./build/byxd --help
```

O segundo comando mostra `byx node` seguido da lista de subcomandos.

### Testar

```bash
make test-unit
```

Cada pacote com testes deve mostrar `ok`; os demais mostram `no test files`. Os testes rodam no próprio processo e não precisam de rede em execução. O alvo usa um `HOME` temporário, porque os testes gravam configuração de nó em `~/.byx`.

```bash
make vet
```

Em um checkout correto, não aponta nada.

### Problemas comuns

| Mensagem | Causa e solução |
| --- | --- |
| `unknown block type: tool` | O Go em uso é antigo para o projeto. Remova `GOTOOLCHAIN=local` ou instale o Go 1.26.12. |
| `missing go.sum entry` ou erro ao baixar módulos | Rode `go mod download` com rede, sem editar o `go.mod`. |
| `directory prefix . does not contain main module` | Execute os comandos na raiz do repositório. |

Não há instruções para entrar em uma rede, porque não existe rede pública. Ainda não há um guia passo a passo para rodar uma cadeia local de um nó.

## Executáveis

| Comando | Descrição |
| --- | --- |
| `byxd` | O único executável deste repositório: nó, cliente de linha de comando e ferramentas de chaves e gênese. Veja `byxd --help`. |

## Processo de desenvolvimento

- `main` é a linha de desenvolvimento. Não é uma versão lançada e pode mudar a qualquer momento.
- Ainda não há versões nem tags. Não trate uma compilação de `main` como adequada para valor real.
- Mudanças chegam por pull requests, com testes. A integração contínua compila e testa em Linux e macOS.
- Mudanças de consenso, economia ou comportamento do protocolo são discutidas antes em uma issue.

## Mapa de diretórios

| Caminho | Conteúdo |
| --- | --- |
| [`cmd/byxd`](cmd/byxd) | Executável do nó e linha de comando |
| [`app`](app) | Montagem da aplicação, conferências de gênese, atualização de rede |
| [`x`](x) | Módulos da BYX |
| [`proto`](proto) | Definições Protocol Buffers |
| [`docs`](docs) | Documentação para desenvolvedores e um arquivo OpenAPI parcial |
| [`scripts`](scripts) | Geração de código |
| [`testutil`](testutil) | Apoio aos testes |
| [`third_party`](third_party) | Pequeno substituto de uma dependência descontinuada |

## Limitações

- Não há auditoria de segurança independente publicada.
- Não há parâmetros econômicos aprovados. Preço de gás, limite de oferta, taxas, divisão de taxas (inclusive queima), cashback e outros números no código são ajustes de desenvolvimento. Não são oferta, preço nem plano de distribuição, e podem mudar.
- Os módulos IBC são dependências, mas não estão conectados. Não há EVM.
- Muitos campos das mensagens são gravados na cadeia como foram enviados, por exemplo nome e endereço da loja, `kyc_ref` e `document_hash` (`x/lojas`), descrição do produto, condição, detalhes de serviço, links e motivo de revogação (`x/certificados`), e memo e `client_ref` (`x/payments`). A lista não é completa. Mesmo uma transação rejeitada pode ficar em um bloco. Dados gravados em uma blockchain são difíceis ou impossíveis de remover: não envie dados pessoais.
- Verificar uma revogação depois que o nó consultado descartou o bloco original continua em validação.
- Interfaces, formatos de estado e caminhos de módulo podem mudar sem aviso antes de um lançamento.

## Contribuição, suporte e segurança

- [Como contribuir](CONTRIBUTING.md) · [Índice da documentação](docs/README.md) · [Módulos](docs/modules.md) · [Guia de desenvolvimento](docs/development.md) · [Testes](docs/testing.md) · [Histórico de mudanças](CHANGELOG.md) (em inglês)
- Dúvidas e erros: issues do GitHub. Não há prazo de resposta garantido.
- Problemas de segurança: **não** abra issue pública com detalhes. Veja [SECURITY.md](SECURITY.md).
- Para segurança ou privacidade do site, escreva para [security@buynnex.com](mailto:security@buynnex.com).

## Licença

[Apache License 2.0](LICENSE). Veja [NOTICE](NOTICE). Componentes de terceiros mantêm as próprias licenças: veja os [avisos de terceiros](THIRD_PARTY_NOTICES.md). O nome BYX e os arquivos de logotipo em [`docs/assets`](docs/assets) não são cobertos por ela.

## Fontes canônicas

- Documentação: <https://buynnex.org/docs/>
- Whitepaper: <https://buynnex.org/whitepaper/>
- Decisões: <https://buynnex.org/docs/decisoes/>
- Estado: <https://buynnex.org/docs/estado/>

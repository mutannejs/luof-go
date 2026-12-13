# ToDo

## Em progresso

#### Melhorar log

- [X] Adicionar config
- [X] Adicionar log na rota GET all-root-categories
- [X] Adicionar log na rota GET /api/

##### Internacionalização

- [X] Baixar `github.com/nicksnyder/go-i18n`
- [X] Criar li18n
- [X] Separar arquivos de tradução em diretório separado
- [X] Chamar li18n em todos lugares que estão utilizando textos mockados
- [X] Log deve considerar tradução definida em env
- [X] api/main deve ter tradução
- [ ] adapters deve ter tradução

##### Gerais

- [ ] Voltar erro ao cliente quando ocorrer panic
- [ ] Todos caminhos calculados pelo projeto não devem depender de git
- [ ] Possibilidade de criar arquivos envs para cada ambiente
- [ ] Rever, documentar e corrigir hooks do git

#### Especificação

- Criar especificação da API usando Swagger (ou outra ferramenta)

## A fazer

#### Autorização e autenticação

#### Documentar

- Organização de arquivos
- Tratamento de erro
- Internacionalização

#### Readme

- Adicionar seção de instalação
- Adicionar outros links em Referências

##### Melhorar testes

- [ ] Corrigir testes em custom_request
- [ ] Criar script para facilitar a execução dos testes, permitindo auditoria mais ágil ao implementar novas funcionalidades
- [ ] Deixar testes mais legíveis, criando métodos específicos para isso

##### Melhorar tratamento de erro

- [ ] Permitir passar estruturas mais complexas para o tratamento de erros do request handler
- [ ] Retornar o erro no request handler em um formato diferente do padrão (dentro de message)

#### Log

- Adicionar testes

#### Sanetização dos dados

- Garantir que todo dado enviado ao banco de dados seja tratado
- Adicionar testes específicos para este escopo: Sql injection, etc.

#### 3 Pilares da observabilidade

- Entender como pode ser empregado no projeto

#### Pre-commit

- Adicionar verficação se todo cc.NoContent é acompanhado de http.StatusNoContent
- Analisar possibilidade de adicionar outra verificações, inclusive semelhantes a anterior

#### Script de teste

- Adicionar script para testar todo o sistema de uma vez
- Possibilida de passar tag ao script

#### Passar todos repositórios aos casos de uso

- Arquivo `mock_repository` foi adicionado, sendo responsável por definir os métodos `NewMockRepository`, `GetMockBelongsTo`, `GetMockCategory` e `GetMockLink`.
- Arquivo `identifiable.go` removido. A interface `Identifiable` foi removida, da mesma forma que os métodos `New[BelongsTo|Category|Link]MockRepository` também, estes foram substituídos pelos métodos definidos em `mock_repository`.
- Todos os métodos `New` dos casos de uso foram atualizados para receber `repository.Repositories` como argumento, e repassar internamente os repositórios usados na instanciação da estrutura.
- Todos os testes em usecase foram atualizados
- Todos os handlers foram atualizados
- Todos os testes foram executados (usecase e /tests/requests) e retoraram ok.

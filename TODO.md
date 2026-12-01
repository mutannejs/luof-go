# ToDo

## Em progresso

#### Melhorar log

- [X] Adicionar config
- [ ] Adicionar log na rota GET all-root-categories
- [ ] Adicionar log na rota GET /api/

#### Testes / Internacionalização / Tratamento de erro

As três tarefas a seguir devem ser feitas em conjunto, ou pelo menos, feitas objetivando facilitar a implementação e integração com as demais.

- [ ] Implementar organização presente na branch i18n
- [ ] Remover arquivos legados quando possível

##### Melhorar testes

- [ ] Criar script para facilitar a execução dos testes, permitindo auditoria mais ágil ao implementar novas funcionalidades
- [ ] Deixar testes mais legíveis, criando métodos específicos para isso

##### Melhorar tratamento de erro

- [ ] Permitir passar estruturas mais complexas para o tratamento de erros do request handler
- [ ] Retornar o erro no request handler em um formato diferente do padrão (dentro de message)

##### Internacionalização

- [ ] Baixar `github.com/nicksnyder/go-i18n`
- [ ] Criar li18n
- [ ] Separar arquivos de tradução em diretório separado
- [ ] Chamar li18n em todos lugares que estão utilizando textos mockados
- [ ] Documentar

## A fazer

#### Log

- Adicionar testes

#### Autorização e autenticação

#### Sanetização dos dados

- Garantir que todo dado enviado ao banco de dados seja tratado
- Adicionar testes específicos para este escopo: Sql injection, etc.

#### Documentar

- Organização de arquivos
- Tratamento de erro

#### 3 Pilares da observabilidade

- Entender como pode ser empregado no projeto

#### Especificação

- Criar especificação da API usando Swagger (ou outra ferramenta)

#### Pre-commit

- Adicionar verficação se todo cc.NoContent é acompanhado de http.StatusNoContent
- Analisar possibilidade de adicionar outra verificações, inclusive semelhantes a anterior

#### Readme

- Adicionar seção de instalação
- Adicionar outros links em Referências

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

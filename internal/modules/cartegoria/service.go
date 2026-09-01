package cartegoria

type Service struct {
    repository Repository
}
func NewService(repository *Repository) Service {
    return Service {
        repository: Repository,
    }
}

func (s *Service) NovaCartegoria(nome string ) error {
    
    if nome == nil {
        return errors.New("Nome de cartegoria e obrigatorio")
    }

    return s.repository.AddCartegoria(nome)
}

func (s *Service) ListarTodasCartegorias() ([] Cartegoria, error) {
    return s.repository.ListarTodasCartegorias()
}
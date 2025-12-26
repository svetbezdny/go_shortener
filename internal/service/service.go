package service

type Service interface {
	Get(slug string) (string, error)
	Create(url string) (string, error)
	Close() error
}

package impostor

type T struct{}

func (*T) Errorf(string, ...any) {}

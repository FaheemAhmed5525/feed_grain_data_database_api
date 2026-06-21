package reader

type Reader interface {
	ReadBatch(size int) ([][]string, error)
}

package replica
type Log struct { epoch uint64 }
func (l *Log) Append(epoch uint64, msg string) error {
	l.epoch = epoch
	return nil
}

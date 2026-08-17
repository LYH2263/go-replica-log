package replica
import "errors"
var ErrStale = errors.New("stale epoch")
type Log struct { epoch uint64 }
func (l *Log) Append(epoch uint64, msg string) error {
	if epoch < l.epoch { return ErrStale }
	l.epoch = epoch
	return nil
}

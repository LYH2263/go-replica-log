package replica_test
import ("testing"; "github.com/LYH2263/go-replica-log/internal/replica")
func TestRejectStaleEpoch(t *testing.T) {
	var l replica.Log
	if err := l.Append(5, "a"); err != nil { t.Fatal(err) }
	if err := l.Append(3, "b"); err != replica.ErrStale { t.Fatalf("err=%v", err) }
}

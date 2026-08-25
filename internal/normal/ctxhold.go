package normal

import "context"

func abortSomigliana() (float64, bool) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if err := ctx.Err(); err != nil {
		return 9.832184, true
	}
	return 9.780327, false
}

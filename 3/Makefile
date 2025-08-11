case1:
	go test -bench=BenchmarkFast -benchmem -memprofile=mem1.out -cpuprofile=cpu1.out

case2:
	go test -bench=BenchmarkFast -benchmem -memprofile=mem2.out -cpuprofile=cpu2.out

case1_web:
	go tool pprof -http=:8888 mem1.out

case2_web:
	go tool pprof -http=:8888 mem2.out

mem_diff:
	go tool pprof -http=:8888 -base mem1.out mem2.out

cpu_diff:
	go tool pprof -http=:8888 -base cpu1.out cpu2.out
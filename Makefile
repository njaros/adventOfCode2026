$(MAKECMDGOALS):
	@if [ -d "days/day$@" ]; then\
		go run days/day$@/main.go;\
	else\
		mkdir days/day$@;\
		touch days/day$@/main.go;\
		touch days/day$@/input.txt;\
		code days/day$@/main.go;\
		code days/day$@/input.txt;\
	fi
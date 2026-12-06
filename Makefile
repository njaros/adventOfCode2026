DIR=days/day$(MAKECMDGOALS)
MAIN=${DIR}/main.go
INPUT=${DIR}/input.txt

$(MAKECMDGOALS):
	@if [ -d "${DIR}" ]; then\
		go run ${MAIN};\
	else\
		mkdir ${DIR};\
		echo "package main" >> ${MAIN};\
		echo "" >> ${MAIN};\
		echo "import (" >> ${MAIN};\
		echo "	\"log\"" >> ${MAIN};\
		echo "	\"os\"" >> ${MAIN};\
		echo ")" >> ${MAIN};\
		echo "" >> ${MAIN};\
		echo "func main() {" >> ${MAIN};\
		echo "	bytes, err := os.ReadFile(\"${INPUT}\")" >> ${MAIN};\
		echo "	if err != nil {" >> ${MAIN};\
		echo "		log.Fatal(err)" >> ${MAIN};\
		echo "	}" >> ${MAIN};\
		echo "" >> ${MAIN};\
		echo "	log.Print(string(bytes))" >> ${MAIN};\
		echo "}" >> ${MAIN};\
		touch ${INPUT};\
		code ${MAIN};\
		code ${INPUT};\
	fi
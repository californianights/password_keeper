generate-test-cover:
	go test -count=1 -covermode=count -coverprofile=cover.out.tmp ./...
	grep -vE 'mock|config|generated|header|document|internal/pb' cover.out.tmp > cover.out
	go tool cover -html=cover.out


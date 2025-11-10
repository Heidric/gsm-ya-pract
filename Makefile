cover:
	go test ./... -coverprofile=coverage.out && go tool cover -func=coverage.out | tail -n1

cover-html: cover
	go tool cover -html=coverage.out -o coverage.html

integration-test:
	go test ./... -tags=integration -run Integration -v
package validator

import "sync"

type StreamResult struct {
	Result Result
}

func ValidateEmailsStream(
	emails []string,
	workers int,
) <-chan Result {

	out := make(chan Result)
	jobs := make(chan string)

	var wg sync.WaitGroup

	worker := func() {
		defer wg.Done()
		for email := range jobs {
			out <- CheckEmailDeep(email)
		}
	}

	if workers < 1 {
		workers = 1
	}

	for i := 0; i < workers; i++ {
		wg.Add(1)
		go worker()
	}

	go func() {
		for _, email := range emails {
			jobs <- email
		}
		close(jobs)
	}()

	go func() {
		wg.Wait()
		close(out)
	}()

	return out
}

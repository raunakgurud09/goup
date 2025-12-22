package validator

import "sync"

func CheckEmailsParallel(emails []string, workers int) []Result {
	jobs := make(chan string)
	results := make(chan Result)

	var wg sync.WaitGroup

	worker := func() {
		defer wg.Done()
		for email := range jobs {
			results <- CheckEmailDeep(email)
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
		close(results)
	}()

	var out []Result
	for r := range results {
		out = append(out, r)
	}

	return out
}

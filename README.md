# Concurrent Development Labs

A collection of Go concurrency lab exercises covering fundamental synchronization patterns and classic concurrency problems.

Repository: https://github.com/BartoszLiberda/concurrent-Dev-Labs

## Contents

- **ConcurrencyEssentials/** — Introductory examples covering atomics (`atomic`), mutexes (`mutex`), channels for signalling (`signalling`), and semaphores (`semaphore`, `sem-ex`).
- **Rendezvous/** — Two-goroutine rendezvous synchronization using an unbuffered channel.
- **Barrier/** — One-shot barrier synchronization across multiple goroutines.
- **ReusableBarrier/** — Two-phase reusable barrier using an atomic counter and buffered channels.
- **DiningPhilosopher/** — Deadlock-free Dining Philosophers solution using ordered `sync.Mutex` forks.
- **ProducerConsumer/** — Bounded-buffer Producer–Consumer solution using a mutex and channel semaphores.
- **ReaderWriter/** — Readers–Writers solution using a mutex, room lock, and turnstile channel to prevent writer starvation.

## Running

From the repository root, run any lab with:

```sh
go run ./Barrier/main.go
```


## License

Licensed under the [BSD 2-Clause License](LICENSE).

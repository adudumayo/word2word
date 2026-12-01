# word2word

word2word is a web-based word ladder game.

The player is given two words of the same length, a start word and a target word. Words are 4 letters long to begin with. The player changes one letter at a time to get from the start word to the target word. Every word along the way has to be a real English word.

Example: Give Start(COLD) and Target(WARM)

COLD -> CORD -> CARD -> WARD -> WARM

## Plan

The backend is written in Go. I am building it step by step and writing tests as I go.

1. Set up the Go module and project structure.
2. Write the core rule: check whether two words differ by exactly one letter.
3. Load a dictionary word list so the game can check whether a word is valid.
4. Use breadth-first search (BFS) to find the shortest path between two words. This makes sure every puzzle can be solved and gives a best score to compare against.
5. Generate puzzles by picking start and target words that have a path between them.
6. Keep track of game state: the current word, the moves made so far, and whether the player has won.
7. Expose the game through an HTTP API.
8. Build a simple frontend to play the game in the browser.

## Running tests

I run them with ```go test```


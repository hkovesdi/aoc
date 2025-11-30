# Advent of code golang "framework"
A minimal go framework for advent of code to minimize boilerplate code creation.

## Creating a new day
Since go does not have a way for dynamic imports some code generator scripts have been created to reduce manual boilerplate creation.  

In order to create a new day run `go run ./scripts/codegen/day $YEAR $DAY`. This will generate the code structure in `years/$year/$day`. It will also run the autoload generator which is neccessary after adding a new day.   

You can run the autoload generator manually with `go run ./scripts/codegen/autoload` although this is not neccessary if you generate the days with the day code generator script.

## Implementing a solution
First, go to the advent of code website and paste your input into `input.txt` which is alongside of your daily program.

In `$DAY.go` all you need to do is return the solution values (Part 1, Part 2) in the `Solve` function of each day, in this specific order. 

By default the input your solutions will receive will be in a single string that contains the contents of each `input.txt`. The `input` package exposes additional parsing functions on the `Input` struct, feel free to use them and expand them as you go.

## Debugging
You can easily debug by running the main.go file with a debugger attached. Here is an example configuration that works with vscode.  

Put this in: `.vscode/launch.json` in the project root.
```json
{
    "version": "0.2.0",
    "configurations": [
        {
            "name": "Launch Package",
            "type": "go",
            "request": "launch",
            "mode": "auto",
            "args": ["2025", "01"],
            "program": "main.go"
        }
    ]
}
```
You need to change the `args` depending on which day you want to debug then press F5.

## Running your solutions
If you want to run your solution just do `go run main.go $YEAR $DAY`.
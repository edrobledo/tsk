# tsk
A lightweight cli task manager

### Features
Adds tasks directly to from your command line and store them in a local file
You can mark your task as completed and list them all to see your progress
Useful in terminal only environments like ssh sessions


```
$ tsk add "This is a new task"
✨ [1] This is a new task
$ tsk add This is a new task too
✨ [2] This is a new task too
```
No need for the explicit string "" argument

List your task
```
$ tsk list
1 This is a new task       []
2 This is a new task too   []
```

Mark your task as done
```
$ tsk done 1
1 This is a new task       [*]
```

Export your tasks to a csv file
```
$ tsk export file.csv
```

### Instalation
Make sure you have go installed an run the following command in your terminal

`$ go install github.com/edrobledo/tsk`

### License
Copyright 2026 Eduardo Robledo <eduardo.robledoh@gmail.com>

Licensed under the Apache License, Version 2.0

### Credits
Eduardo Robledo Herández
E-Mail: eduardo.robledoh@gmail.com

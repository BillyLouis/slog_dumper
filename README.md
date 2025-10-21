# slog_dumper
### This code is a sample on how to dump log.Println() messages and fmt.Error() into the Slog Package to pass the Cycoder test vialtions
``` shell
The messages to the slog are log into a log file rather than the terminal, they can also be seen in the browser using http. The HTTP implementation
is a footstool to use Certificate prio to READ|WRITE|DELETE the log file.
```
# Contract:
``` plaintext
//======================================================================================+
// CONTRACT: Sending log.Println() and Error message to SLOG package                    |
// To get the logfile.log to be updated even though the browser is not being refresh    |
// and use go rountine that use "wg sync.WaitGroup" and wg.Add() wg.Done etc ... ,      |
// select{} is not used for go routines.                                                |
// Use only local variables that would be declared and passed as arguments in the       |
// "main function" using a "handlerWithMsg function".                                   |
// Also, "mu sync.Mutex" & "wg sync.WaitGroup" isprefered to be declared in the         |
// "main function" as well.                                                             |
// Lastly, a streamer function is an example on how to use any functions in a program   |
// to update the message in the log file.                                               |
//======================================================================================+

```

### To Do:
        1): Change the HTTP logger to use handshake and certificate to READ|WRTIE|DELETE the log
        2): Full integration in an existing program.


## Authors
- [Billy Louis](): Golang code to pass log statement vilolations, a stepping tool used for other repo with log messages issues replacing "log.print" with "slog".

## Badges
Hardware Team: [NSAL.com](https://NSAL.com/)

[![NSA License](https://img.shields.io/badge/License-NSAL-green.svg)](https://choosealicense.com/licenses/nsal/)

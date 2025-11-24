# container-from-scratch
docker from scratch with go (i followd liz rice conference)     
the goal of this to build a simple container from scratch that can be used like this           
```
go run main.go run <cmd> <params>
```
    

here are some notes i took :    
### namespaces :   
we basically limit what the process can see (with syscalls), which is one of the particular things of containers    


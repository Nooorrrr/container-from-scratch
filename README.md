# container-from-scratch
docker from scratch with go (i followd liz rice conference)     
the goal of this to build a simple container from scratch (with the use of an ubuntufs) that can be used like this           
```
sudo go run main.go run <cmd> <params>
```
    

here are some notes i took :    
**namespaces: **we basically limit what the process can see (with syscalls), which is one of the particular things of containers   

**CGroups: ** we limit resources of containers in our case the number oof processes


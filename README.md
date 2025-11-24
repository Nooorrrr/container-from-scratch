# container-from-scratch
container from scratch with go (i followd liz rice conference)     
the goal of this to build a simple container from scratch (with the use of an ubuntufs) that can be used like this           
```
sudo go run main.go run <cmd> <params>
```
    

this container has a :    
**namespace:** we basically limit what the process can see (with syscalls), which is one of the particular things of containers making it look like this     
```
root@container:/#
```

**CGroups:** we limit resources of containers in our case here we limited the number oof processes to 20


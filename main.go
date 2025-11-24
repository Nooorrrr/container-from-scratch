package main

import (
	"fmt"
	"os"
	"os/exec"
	"syscall"
	"path/filepath"
	"io/ioutil"
	"strconv"
)

func main(){
	switch os.Args[1]{
	case "run":
		run()
	case "child":
		child()
	default : 
	panic("bad command")
	}      
}

func run(){
	fmt.Printf("Running %v as %d\n", os.Args[2:],os.Getpid())

	cmd := exec.Command("/proc/self/exe", append([]string{"child"}, os.Args[2:]...)...)
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	cmd.SysProcAttr = &syscall.SysProcAttr{
		Cloneflags:   syscall.CLONE_NEWUTS | syscall.CLONE_NEWPID | syscall.CLONE_NEWNS,
		Unshareflags: syscall.CLONE_NEWNS,
	}
	cmd.Run()

	//bsh nsettiw hostname we cant run it here psk it runs after it exits the command so we have this process clone anther process clone anotehr proces li fiha nruniw lcommand
	//syscall.Sethostname([]byte("container"))
}

func child(){
	fmt.Printf("Running %v as %d\n", os.Args[2:],os.Getpid())

	cg()
	cmd := exec.Command(os.Args[2],os.Args[3:]...)
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	syscall.Sethostname([]byte("container"))

	//make it private
	//syscall.Mount("", "/", "", syscall.MS_PRIVATE|syscall.MS_REC, "")

	//we spcify hna the root directory te3 filestystem 
	syscall.Chroot("/home/camatchoo/ubuntufs")
	os.Chdir("/")
	
	syscall.Mount("proc","proc","proc",0,"")




	
	cmd.Run()
	syscall.Unmount("/proc",0)
	
}

func cg() {
    cgroups := "/sys/fs/cgroup/"
    containerCgroup := filepath.Join(cgroups, "camatchoo")
    must(os.MkdirAll(containerCgroup, 0755))
    // we limit processes to 20
    must(ioutil.WriteFile(filepath.Join(containerCgroup, "pids.max"), []byte("20"), 0644))
    must(ioutil.WriteFile(filepath.Join(containerCgroup, "cgroup.procs"), []byte(strconv.Itoa(os.Getpid())), 0644))
}



func must(err error){
	if err != nil{
		panic(err)
	}
}
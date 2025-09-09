
package main

import (
    "fmt"
    "log"
    "net/http"
)



func formHandler(w http.ResponseWriter,r *http.Request)  {
    if err := r.ParseForm();err !=nil{
        fmt.Fprint(w,"praseform err",err)
        return
    }
    fmt.Fprint(w,"success")
    name:=r.FormValue("name")
    address:=r.FormValue("address")
    fmt.Fprintf(w, "Name = %s\n", name)
	fmt.Fprintf(w, "Address = %s\n", address)

}

func helloHandler(w http.ResponseWriter,r *http.Request){
    if r.URL.Path != "/hello"{
        http.Error(w,"404 not found",http.StatusNotFound)
        return
    }

    if r.Method != "GET"{
        http.Error(w,"should be get method",http.StatusNotFound)
        return
    }

    fmt.Fprint(w,"helloooo")
}

func main(){
    fileserver := http.FileServer(http.Dir("./static"))
    http.Handle("/",fileserver)
    http.HandleFunc("/form",formHandler)
    http.HandleFunc("/hello",helloHandler)

    fmt.Println("staritng.")
    if err:= http.ListenAndServe(":8080",nil); err !=nil{
        log.Fatal(err)
    }

}
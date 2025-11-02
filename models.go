package main

type Job struct {
    ID        int    `json:"id"`
    Title     string `json:"title"`
    Company   string `json:"company"`
    Salary    int    `json:"salary"`
    CreatedAt string `json:"created_at"`
}

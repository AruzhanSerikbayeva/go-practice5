package main

import (
    "encoding/json"
    "fmt"
    "log"
    "net/http"
    "strconv"
    "time"

    "github.com/gorilla/mux"
)

func main() {
    InitDB() // подключаемся к базе и создаём таблицу

    r := mux.NewRouter()
    r.HandleFunc("/jobs", GetJobsHandler).Methods("GET")

    fmt.Println("Server running on :8080")
    log.Fatal(http.ListenAndServe(":8080", r))
}

func GetJobsHandler(w http.ResponseWriter, r *http.Request) {
    start := time.Now()

    baseQuery := "SELECT id, title, company, salary, created_at FROM jobs"
    filters := []interface{}{}
    whereParts := []string{}

    // Фильтр по компании
    company := r.URL.Query().Get("company")
    if company != "" {
        whereParts = append(whereParts, fmt.Sprintf("company = $%d", len(filters)+1))
        filters = append(filters, company)
    }

    // Пагинация
    afterID := r.URL.Query().Get("after_id")
    if afterID != "" {
        idVal, err := strconv.Atoi(afterID)
        if err == nil {
            // Для keyset pagination нужно сравнивать created_at и id
            whereParts = append(whereParts, fmt.Sprintf(
                "(created_at, id) < ((SELECT created_at FROM jobs WHERE id = $%d), $%d)",
                len(filters)+1, len(filters)+2))
            filters = append(filters, idVal, idVal)
        }
    }

    // Лимит
    limit := 10
    if limitStr := r.URL.Query().Get("limit"); limitStr != "" {
        if l, err := strconv.Atoi(limitStr); err == nil {
            limit = l
        }
    }

    // Собираем итоговый SQL
    query := baseQuery
    if len(whereParts) > 0 {
        query += " WHERE " + joinWithAnd(whereParts)
    }
    query += fmt.Sprintf(" ORDER BY created_at DESC, id DESC LIMIT $%d", len(filters)+1)
    filters = append(filters, limit)

    // Выполняем запрос
    rows, err := DB.Query(query, filters...)
    if err != nil {
        http.Error(w, err.Error(), http.StatusInternalServerError)
        return
    }
    defer rows.Close()

    jobs := []Job{}
    lastID := 0

    for rows.Next() {
        var j Job
        if err := rows.Scan(&j.ID, &j.Title, &j.Company, &j.Salary, &j.CreatedAt); err != nil {
            http.Error(w, err.Error(), http.StatusInternalServerError)
            return
        }
        jobs = append(jobs, j)
        lastID = j.ID
    }

    // Заголовки и ответ
    w.Header().Set("Content-Type", "application/json")
    w.Header().Set("X-Query-Time", time.Since(start).String())

    resp := map[string]interface{}{
        "items":         jobs,
        "next_after_id": lastID,
    }

    json.NewEncoder(w).Encode(resp)
}

// Вспомогательная функция для объединения условий WHERE
func joinWithAnd(parts []string) string {
    if len(parts) == 0 {
        return ""
    }
    result := parts[0]
    for i := 1; i < len(parts); i++ {
        result += " AND " + parts[i]
    }
    return result
}

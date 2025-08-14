package api

import (
	"database/sql"
	"net/http"
	"strconv"
	"testtask/db"
	"testtask/entity"

	"github.com/gin-gonic/gin"
)

func GetProducts(g *gin.Context){
	query:= `SELECT p.id, p.name, p.quantity, p.unit_coast, m.id as measure_id, m.name as measure_name
    	FROM products p
    	LEFT JOIN measures m ON p.measure_id = m.id`
	rows, err := db.DB.Query(query)
	if err!= nil{
		g.JSON(http.StatusInternalServerError, gin.H{"err" : err.Error()})
	}
	defer rows.Close()

	var products []entity.Product
	for rows.Next(){
		var p entity.Product
		var measure_name sql.NullString
		var measureID sql.NullInt64
		err := rows.Scan(&p.ID, &p.Name, &p.Quantity, &p.Unit_coast, &measureID, &measure_name)
		if err != nil{
			g.JSON(http.StatusInternalServerError, gin.H{"err" : err.Error()})
			return
		}

	if measureID.Valid && measure_name.Valid {
    	p.Measure = entity.Measure{
        	ID:   int(measureID.Int64),
        	Name: measure_name.String,
    	}
	}
		products = append(products, p)
	}
	g.JSON(http.StatusOK, products)
}

func GetProduct(g *gin.Context){
	id, err := strconv.Atoi(g.Param("id"))
	if err!= nil{
		g.JSON(http.StatusBadRequest, gin.H{"err" : err.Error()})
		return
	}
	query:=`
		SELECT p.id, p.name, p.quantity, p.unit_coast, m.id as measure_id, m.name as measure_name
    	FROM products p
    	LEFT JOIN measures m ON p.measure_id = m.id
    	WHERE p.id = $1`

	var p entity.Product
	var measureID sql.NullInt64
	var measure_name sql.NullString
	row := db.DB.QueryRow(query, id)
	err = row.Scan(&p.ID, &p.Name, &p.Quantity, &p.Unit_coast, &measureID, &measure_name)
	if err!=nil{
		if err == sql.ErrNoRows{
			g.JSON(http.StatusNotFound, gin.H{"err" : "Такого продукта нет"})
			return
		}else{
			g.JSON(http.StatusInternalServerError, gin.H{"err": err.Error()})
			return
		}
	}

	if measureID.Valid && measure_name.Valid {
    	p.Measure = entity.Measure{
        	ID:   int(measureID.Int64),
        	Name: measure_name.String,
    	}
	}
	g.JSON(http.StatusOK, p)
}

func AddProduct(g *gin.Context){

	var product entity.Product
	var measure entity.Measure
	if err := g.ShouldBindBodyWithJSON(&product); err != nil{
		g.JSON(http.StatusBadRequest, gin.H{"Err": err.Error()})
	return
	}

	if product.Measure.Name != ""{

		measureID, err := AddMesure(product.Measure.Name)
		
		if err!=nil{
			g.JSON(http.StatusBadRequest, gin.H{"Err": err.Error()})
			return
		}
		measure.ID = measureID
	}

	query:=`
		INSERT INTO products (name, quantity, unit_coast, measure_id)
		VALUES ($1, $2, $3, $4)
		RETURNING id`
	
	var productID int

	err:= db.DB.QueryRow(
		query,
		product.Name,
		product.Quantity,
		product.Unit_coast,
		measure.ID,
	).Scan(&productID)

	if err!=nil{
		g.JSON(http.StatusInternalServerError, gin.H{"err": err.Error()})
		return
	}

	g.JSON(http.StatusCreated, gin.H{"id": productID})

}

func AddMesure(measureName string) (int, error) {
	var measureID int

	err := db.DB.QueryRow(
		"SELECT id FROM measures WHERE name = $1",
		measureName,
	).Scan(&measureID)

	if err == sql.ErrNoRows {
		err = db.DB.QueryRow(
			"INSERT INTO measures (name) VALUES ($1) RETURNING id",
			measureName,
		).Scan(&measureID)
	}

	return measureID, err
}

func PutProduct(g *gin.Context){
	id, err:= strconv.Atoi(g.Param("id"))
	if err!=nil{
		g.JSON(http.StatusBadRequest, gin.H{"err": err.Error()})
		return
	}
	var product entity.Product

	if err:= g.ShouldBindBodyWithJSON(&product); err!=nil{
		g.JSON(http.StatusBadRequest, gin.H{"err" : err.Error()})
		return
	}

	tx, err:= db.DB.Begin()
	if err!=nil{
		g.JSON(http.StatusInternalServerError, gin.H{"err" : err.Error()})
		return
	}
	defer tx.Rollback()

	result, err := tx.Exec(`
		WITH current_measure AS (
            SELECT measure_id FROM products WHERE id = $5 FOR UPDATE
        ),
        updated_measure AS (
            UPDATE measures m
            SET name = $4
            FROM current_measure cm
        	WHERE m.id = cm.measure_id
            RETURNING m.id
        )
        UPDATE products p
        SET 
            name = COALESCE($1, p.name),
            quantity = COALESCE($2, p.quantity),
            unit_coast = COALESCE($3, p.unit_coast)
        FROM updated_measure
       WHERE p.id = $5
		RETURNING p.*`,
		product.Name, 
		product.Quantity,
		product.Unit_coast,
		product.Measure.Name,
		id,)
		
	if err!= nil{
		g.JSON(http.StatusInternalServerError, gin.H{"err":err.Error()})
		return
	}
	rowsUpd, _ := result.RowsAffected()
	if rowsUpd == 0{
		g.JSON(http.StatusNotFound, gin.H{"err": err.Error()})
		return
	}

	if err := tx.Commit(); err!=nil{
		g.JSON(http.StatusInternalServerError, gin.H{"err": err.Error()})
		return
	}
}

func GetMeasure(g *gin.Context){
	query:= `SELECT *
        FROM measures`
	rows, err := db.DB.Query(query)
	
	if err!= nil{
		g.JSON(http.StatusInternalServerError, gin.H{"err" : err.Error()})
	}
	defer rows.Close()

	var measures[]entity.Measure
	for rows.Next(){
		var p entity.Measure
		err := rows.Scan(&p.ID, &p.Name)
		if err != nil{
			g.JSON(http.StatusInternalServerError, gin.H{"err" : err.Error()})
			return
		}

		measures = append(measures, p)
	}
	g.JSON(http.StatusOK, measures)

}

func AddMesuree(g *gin.Context){
	var measure entity.Measure
	if err := g.ShouldBindBodyWithJSON(&measure); err != nil{
		g.JSON(http.StatusBadRequest, gin.H{"Err": err.Error()})
	return
	}

	query:=`
		INSERT INTO measures (name)
		VALUES ($1)
		RETURNING id`
	
	var measureID int

	err:= db.DB.QueryRow(
		query,
		measure.Name,
	).Scan(&measureID)

	if err!=nil{
		g.JSON(http.StatusInternalServerError, gin.H{"err": err.Error()})
		return
	}

	g.JSON(http.StatusCreated, gin.H{"id": measureID})

}

func DeleteMeasure(g *gin.Context){
	id, err := strconv.Atoi(g.Param("id"))
	if err!=nil{
		g.JSON(http.StatusBadRequest, gin.H{"err": err.Error()})
		return
	}
	tx, err:= db.DB.Begin()
	if err!=nil{
		g.JSON(http.StatusInternalServerError, gin.H{"err" : err.Error()})
		return
	}
	defer tx.Rollback()
	var used bool
	err = tx.QueryRow(`SELECT EXISTS(SELECT 1 FROM products WHERE measure_id = $1)`,id).Scan(&used)
	if used{
		g.JSON(http.StatusConflict, gin.H{"err" : err.Error()})
		return
	}
	result, err := tx.Exec(`DELETE FROM measures WHERE id = $1`, id,)
	
	if err!=nil{
		g.JSON(http.StatusInternalServerError, gin.H{"err": err.Error()})
		return
	}
	rowsDel, _ := result.RowsAffected()
	if rowsDel == 0{
		g.JSON(http.StatusNotFound, gin.H{"err": err.Error()})
		return
	}

	if err := tx.Commit(); err!=nil{
		g.JSON(http.StatusInternalServerError, gin.H{"err": err.Error()})
		return
	}
}

func DeleteProduct(g *gin.Context){
	id,err:= strconv.Atoi(g.Param("id"))
	if err!= nil{
		g.JSON(http.StatusBadRequest, gin.H{"err": err.Error()})
		return
	}
	tx, err:= db.DB.Begin()
	if err!=nil{
		g.JSON(http.StatusInternalServerError, gin.H{"err" : err.Error()})
		return
	}
	defer tx.Rollback()
	result, err := tx.Exec(`DELETE FROM products WHERE id = $1`, id,)
	if err!= nil{
		g.JSON(http.StatusInternalServerError, gin.H{"err":err.Error()})
		return
	}
	rowsDel, _ := result.RowsAffected()
	if rowsDel == 0{
		g.JSON(http.StatusNotFound, gin.H{"err": err.Error()})
		return
	}

	if err := tx.Commit(); err!=nil{
		g.JSON(http.StatusInternalServerError, gin.H{"err": err.Error()})
		return
	}
}
func PutMeasure(g *gin.Context){
	id, err:= strconv.Atoi(g.Param("id"))
	if err!=nil{
		g.JSON(http.StatusBadRequest, gin.H{"err": err.Error()})
		return
	}
	var measure entity.Measure

	if err:= g.ShouldBindBodyWithJSON(&measure); err!=nil{
		g.JSON(http.StatusBadRequest, gin.H{"err" : err.Error()})
		return
	}

	tx, err:= db.DB.Begin()
	if err!=nil{
		g.JSON(http.StatusInternalServerError, gin.H{"err" : err.Error()})
		return
	}
	defer tx.Rollback()
	result, err := tx.Exec(`UPDATE measures SET name = $1 WHERE id = $2`,measure.Name, id,)
	if err!= nil{
		g.JSON(http.StatusInternalServerError, gin.H{"err":err.Error()})
		return
	}
	rowsUpd, _ := result.RowsAffected()
	if rowsUpd == 0{
		g.JSON(http.StatusNotFound, gin.H{"err": err.Error()})
		return
	}

	if err := tx.Commit(); err!=nil{
		g.JSON(http.StatusInternalServerError, gin.H{"err": err.Error()})
		return
	}
}

func GetInformation(g *gin.Context){
	id, err := strconv.Atoi(g.Param("id"))
	if err!= nil{
		g.JSON(http.StatusBadRequest, gin.H{"err" : err.Error()})
		return
	}
	query:=`
		SELECT id, name
    	FROM products
    	WHERE measure_id = $1`

	var ID int
	var Name string

	row := db.DB.QueryRow(query, id)
	err = row.Scan(&ID, &Name)
	if err!=nil{
		if err == sql.ErrNoRows{
			g.JSON(http.StatusNotFound, gin.H{"err" : "Такого продукта нет"})
			return
		}else{
			g.JSON(http.StatusInternalServerError, gin.H{"err": err.Error()})
			return
		}
	}	
	 g.JSON(http.StatusOK, gin.H{
        "id":   ID,
        "name": Name,
    })
	
}


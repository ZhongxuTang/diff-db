package diff

import (
	"log"
	"sort"
	"strings"

	"github.com/ZhongxuTang/diff-db/config"
)

const showTablesSql = "show tables"

func TablesDiff() {
	if len(config.DBArray) < 2 {
		log.Println("need at least two database connections")
		return
	}

	dbTableMap := showTables()
	dbFieldMap := showFields()
	for i := 0; i+1 < len(config.DBArray); i += 2 {
		leftDB := config.DBArray[i]
		rightDB := config.DBArray[i+1]
		compareTables(
			leftDB.DbName,
			dbTableMap[leftDB.DbName],
			dbFieldMap[leftDB.DbName],
			rightDB.DbName,
			dbTableMap[rightDB.DbName],
			dbFieldMap[rightDB.DbName],
		)
	}
}

func showTables() map[string][]string {
	dbTableMap := map[string][]string{}
	for _, db := range config.DBArray {
		rows, err := db.Db.Query(showTablesSql)
		if err != nil {
			if rows != nil {
				_ = rows.Close()
			}
			log.Println("show tables err", err)
			continue
		}
		var tableNames []string
		for rows.Next() {
			tableName := ""
			if err := rows.Scan(&tableName); err != nil {
				log.Printf("scan table name err, db name is %s, err info is: %s", db.DbName, err)
				continue
			}
			tableNames = append(tableNames, tableName)
		}
		if err := rows.Err(); err != nil {
			log.Printf("read table list err, db name is %s, err info is: %s", db.DbName, err)
		}
		_ = rows.Close()
		sort.Strings(tableNames)
		log.Printf("db %s has %d tables", db.DbName, len(tableNames))

		dbTableMap[db.DbName] = tableNames

	}
	return dbTableMap
}

func showFields() map[string]map[string][]descTable {
	dbFieldMap := make(map[string]map[string][]descTable, len(config.DBArray))
	for _, db := range config.DBArray {
		fields := loadSchemaDescInfo(db)
		dbFieldMap[db.DbName] = fields
		log.Printf("db %s has %d tables with field metadata", db.DbName, len(fields))
	}
	return dbFieldMap
}

func compareTables(leftDB string, leftTables []string, leftFields map[string][]descTable, rightDB string, rightTables []string, rightFields map[string][]descTable) {
	leftIndex := indexNames(leftTables)
	rightIndex := indexNames(rightTables)

	onlyLeft, onlyRight, common := diffNames(leftIndex, rightIndex)

	log.Println("============================================================")
	log.Printf("database diff: %s <-> %s", leftDB, rightDB)
	log.Printf("table count: %s=%d, %s=%d, common=%d", leftDB, len(leftTables), rightDB, len(rightTables), len(common))

	printNameGroup("tables only in "+leftDB, onlyLeft)
	printNameGroup("tables only in "+rightDB, onlyRight)

	if len(common) == 0 {
		log.Println("no common tables, skip field comparison")
		return
	}

	log.Println("field diff:")
	hasFieldDiff := false
	usePreloadedFields := leftFields != nil && rightFields != nil
	for _, tableKey := range common {
		leftTable := leftIndex[tableKey]
		rightTable := rightIndex[tableKey]
		leftObj := TableDiffObj{DbName: leftDB, TableName: leftTable}
		rightObj := TableDiffObj{DbName: rightDB, TableName: rightTable}
		hasDiff := false
		if usePreloadedFields {
			hasDiff = compareTableFields(leftObj, leftFields[tableKey], rightObj, rightFields[tableKey])
		} else {
			hasDiff = FieldsDiff(leftObj, rightObj)
		}
		if hasDiff {
			hasFieldDiff = true
		}
	}
	if !hasFieldDiff {
		log.Println("  no field difference in common tables")
	}
}

func indexNames(names []string) map[string]string {
	index := make(map[string]string, len(names))
	for _, name := range names {
		index[normalizeName(name)] = name
	}
	return index
}

func diffNames(leftIndex, rightIndex map[string]string) (onlyLeft []string, onlyRight []string, common []string) {
	for key, name := range leftIndex {
		if _, ok := rightIndex[key]; ok {
			common = append(common, key)
			continue
		}
		onlyLeft = append(onlyLeft, name)
	}
	for key, name := range rightIndex {
		if _, ok := leftIndex[key]; !ok {
			onlyRight = append(onlyRight, name)
		}
	}
	sort.Strings(onlyLeft)
	sort.Strings(onlyRight)
	sort.Strings(common)
	return onlyLeft, onlyRight, common
}

func printNameGroup(title string, names []string) {
	if len(names) == 0 {
		log.Printf("%s: none", title)
		return
	}
	log.Printf("%s (%d):", title, len(names))
	for _, name := range names {
		log.Printf("  - %s", name)
	}
}

func normalizeName(name string) string {
	return strings.ToLower(strings.TrimSpace(name))
}

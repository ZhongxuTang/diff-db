package diff

import (
	"database/sql"
	"fmt"
	"log"
	"sort"
	"strings"

	"github.com/ZhongxuTang/diff-db/config"
)

type TableDiffObj struct {
	DbName    string
	TableName string
}

const descSql = "desc "
const showColumnsSql = `
select TABLE_NAME, COLUMN_NAME, COLUMN_TYPE, IS_NULLABLE, COLUMN_KEY, COLUMN_DEFAULT, EXTRA
from information_schema.COLUMNS
where TABLE_SCHEMA = database()
order by TABLE_NAME, ORDINAL_POSITION`

type descTable struct {
	tableName    string
	fieldName    string
	fieldType    string
	fieldNull    string
	fieldKey     string
	fieldDefault sql.NullString
	fieldExtra   string
}

// FieldsDiff Field Comparison
func FieldsDiff(tableObjs ...TableDiffObj) bool {
	if len(tableObjs) != 2 {
		log.Printf("field comparison requires exactly two tables, got %d", len(tableObjs))
		return false
	}

	leftObj := tableObjs[0]
	rightObj := tableObjs[1]
	leftDB, exist := config.GetDB(leftObj.DbName)
	if !exist {
		log.Printf("database [%s] does not exist", leftObj.DbName)
		return false
	}
	rightDB, exist := config.GetDB(rightObj.DbName)
	if !exist {
		log.Printf("database [%s] does not exist", rightObj.DbName)
		return false
	}

	leftFields := loadTableDescInfo(leftDB, leftObj)
	rightFields := loadTableDescInfo(rightDB, rightObj)
	if len(leftFields) == 0 {
		log.Printf("  [%s] table does not exist or has no fields in [%s]", leftObj.TableName, leftObj.DbName)
		return true
	}
	if len(rightFields) == 0 {
		log.Printf("  [%s] table does not exist or has no fields in [%s]", rightObj.TableName, rightObj.DbName)
		return true
	}

	return compareTableFields(leftObj, leftFields, rightObj, rightFields)
}

// load table desc info
func loadTableDescInfo(db config.DB, tableObj TableDiffObj) []descTable {
	//log.Println("---------------- query", db.DbName, "-", tableObj.TableName, "desc -------------------")
	rows, err := db.Db.Query(descSql + quoteIdentifier(tableObj.TableName))
	if err != nil {
		log.Printf("desc table err, db name is %s, table name is %s, err info is: %s", tableObj.DbName, tableObj.TableName, err)
		return nil
	}
	if rows == nil {
		return nil
	}
	defer func() { _ = rows.Close() }()
	var tableDescValueArray []descTable
	for rows.Next() {
		var descTableInfo descTable
		if err := rows.Scan(&descTableInfo.fieldName, &descTableInfo.fieldType, &descTableInfo.fieldNull, &descTableInfo.fieldKey,
			&descTableInfo.fieldDefault, &descTableInfo.fieldExtra); err != nil {
			log.Printf("scan desc table err, db name is %s, table name is %s, err info is: %s", tableObj.DbName, tableObj.TableName, err)
			continue
		}
		descTableInfo.tableName = tableObj.TableName
		tableDescValueArray = append(tableDescValueArray, descTableInfo)
	}
	if err := rows.Err(); err != nil {
		log.Printf("read desc table err, db name is %s, table name is %s, err info is: %s", tableObj.DbName, tableObj.TableName, err)
	}
	return tableDescValueArray
}

func loadSchemaDescInfo(db config.DB) map[string][]descTable {
	rows, err := db.Db.Query(showColumnsSql)
	if err != nil {
		log.Printf("load schema fields err, db name is %s, err info is: %s", db.DbName, err)
		return nil
	}
	if rows == nil {
		return nil
	}
	defer func() { _ = rows.Close() }()

	tableFields := make(map[string][]descTable)
	for rows.Next() {
		var descTableInfo descTable
		if err := rows.Scan(&descTableInfo.tableName, &descTableInfo.fieldName, &descTableInfo.fieldType, &descTableInfo.fieldNull, &descTableInfo.fieldKey,
			&descTableInfo.fieldDefault, &descTableInfo.fieldExtra); err != nil {
			log.Printf("scan schema fields err, db name is %s, err info is: %s", db.DbName, err)
			continue
		}
		tableKey := normalizeName(descTableInfo.tableName)
		tableFields[tableKey] = append(tableFields[tableKey], descTableInfo)
	}
	if err := rows.Err(); err != nil {
		log.Printf("read schema fields err, db name is %s, err info is: %s", db.DbName, err)
	}
	return tableFields
}

// print diff res info
func compareTableFields(leftObj TableDiffObj, leftFields []descTable, rightObj TableDiffObj, rightFields []descTable) bool {
	if len(leftFields) == 0 {
		log.Printf("  [%s] table does not exist or has no fields in [%s]", leftObj.TableName, leftObj.DbName)
		return true
	}
	if len(rightFields) == 0 {
		log.Printf("  [%s] table does not exist or has no fields in [%s]", rightObj.TableName, rightObj.DbName)
		return true
	}

	leftIndex := indexFields(leftFields)
	rightIndex := indexFields(rightFields)
	onlyLeft, onlyRight, common := diffNamesFromFields(leftIndex, rightIndex)

	var changes []fieldChange
	for _, fieldKey := range common {
		leftField := leftIndex[fieldKey]
		rightField := rightIndex[fieldKey]
		diffItems := compareField(leftField, rightField)
		if len(diffItems) > 0 {
			changes = append(changes, fieldChange{
				fieldName: leftField.fieldName,
				items:     diffItems,
			})
		}
	}

	if len(onlyLeft) == 0 && len(onlyRight) == 0 && len(changes) == 0 {
		return false
	}

	log.Printf("  table %s:", leftObj.TableName)
	printFieldGroup("only in "+leftObj.DbName, onlyLeft)
	printFieldGroup("only in "+rightObj.DbName, onlyRight)
	if len(changes) > 0 {
		log.Println("    modified fields:")
		for _, change := range changes {
			log.Printf("      - %s", change.fieldName)
			for _, item := range change.items {
				log.Printf("          %s: %s -> %s", item.name, item.leftValue, item.rightValue)
			}
		}
	}
	return true
}

type fieldChange struct {
	fieldName string
	items     []fieldDiffItem
}

type fieldDiffItem struct {
	name       string
	leftValue  string
	rightValue string
}

func indexFields(fields []descTable) map[string]descTable {
	index := make(map[string]descTable, len(fields))
	for _, field := range fields {
		index[normalizeName(field.fieldName)] = field
	}
	return index
}

func diffNamesFromFields(leftIndex, rightIndex map[string]descTable) (onlyLeft []string, onlyRight []string, common []string) {
	for key, field := range leftIndex {
		if _, ok := rightIndex[key]; ok {
			common = append(common, key)
			continue
		}
		onlyLeft = append(onlyLeft, field.fieldName)
	}
	for key, field := range rightIndex {
		if _, ok := leftIndex[key]; !ok {
			onlyRight = append(onlyRight, field.fieldName)
		}
	}
	sort.Strings(onlyLeft)
	sort.Strings(onlyRight)
	sort.Strings(common)
	return onlyLeft, onlyRight, common
}

func compareField(leftField, rightField descTable) []fieldDiffItem {
	checks := []struct {
		name  string
		left  string
		right string
	}{
		{name: "type", left: leftField.fieldType, right: rightField.fieldType},
		{name: "null", left: leftField.fieldNull, right: rightField.fieldNull},
		{name: "key", left: leftField.fieldKey, right: rightField.fieldKey},
		{name: "default", left: formatNullString(leftField.fieldDefault), right: formatNullString(rightField.fieldDefault)},
		{name: "extra", left: leftField.fieldExtra, right: rightField.fieldExtra},
	}

	var diffItems []fieldDiffItem
	for _, check := range checks {
		if normalizeCompareValue(check.left) == normalizeCompareValue(check.right) {
			continue
		}
		diffItems = append(diffItems, fieldDiffItem{
			name:       check.name,
			leftValue:  emptyValue(check.left),
			rightValue: emptyValue(check.right),
		})
	}
	return diffItems
}

func printFieldGroup(title string, fields []string) {
	if len(fields) == 0 {
		return
	}
	log.Printf("    %s:", title)
	for _, field := range fields {
		log.Printf("      - %s", field)
	}
}

func formatNullString(value sql.NullString) string {
	if !value.Valid {
		return "NULL"
	}
	return value.String
}

func normalizeCompareValue(value string) string {
	return strings.ToLower(strings.TrimSpace(value))
}

func emptyValue(value string) string {
	if strings.TrimSpace(value) == "" {
		return "(empty)"
	}
	return value
}

func quoteIdentifier(identifier string) string {
	return fmt.Sprintf("`%s`", strings.ReplaceAll(identifier, "`", "``"))
}

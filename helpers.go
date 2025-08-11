package auditer

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/xwb1989/sqlparser"
)

// Query Converters

func qDeleteToSelectAll(s string) string {
	return strings.Replace(s, DELETE_Q, SELECT_ALL_Q, 1)
}

func qUpdateToSelectAll(updateQuery string) (string, error) {
	query, err := sqlparser.Parse(updateQuery)
	if err != nil {
		return "", err
	}

	updateStmt, ok := query.(*sqlparser.Update)
	if !ok {
		return "", fmt.Errorf("query is not an update statement")
	}

	selectQuery := &sqlparser.Select{
		Comments: updateStmt.Comments,
		From:     updateStmt.TableExprs,
		Where:    updateStmt.Where,
		SelectExprs: sqlparser.SelectExprs{
			&sqlparser.StarExpr{},
		},
	}

	selectSQL := sqlparser.String(selectQuery)
	// Reason : named placeholder will not present for current logic
	// selectSQL = replaceNamedPlaceHoldersToQuestionMark(selectSQL)
	zlog.Debugln("Generated from updateSQL => select SQL : ", selectSQL)

	_, err = sqlparser.Parse(selectSQL)
	if err != nil {
		return "", fmt.Errorf("generated SQL is not valid: %v", err)
	}

	return selectSQL, nil
}

func replacePlaceHolderWithVars(query string, placeHolder string, vars []interface{}) string {
	if len(vars) == 0 {
		return query
	}

	for _, v := range vars {
		vStr := fmt.Sprintf("%v", v)
		query = strings.Replace(query, placeHolder, vStr, 1)
	}

	return query
}

func replaceNamedPlaceHoldersToQuestionMark(s string) string {
	re := regexp.MustCompile(`:[a-zA-Z0-9_]+`)
	return re.ReplaceAllString(s, "?")
}

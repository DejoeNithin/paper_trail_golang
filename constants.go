package auditer

// DB Actions
const CREATE_ACTION = "CREATE"
const UPDATE_ACTION = "UPDATE"
const DELETE_ACTION = "DELETE"

var ALL_ACTION = []string{CREATE_ACTION, UPDATE_ACTION, DELETE_ACTION}

// DMLs
const INSERT_DML = "INSERT"
const UPDATE_DML = "UPDATE"
const DELETE_DML = "DELETE"

// Audits
type AuditKeyType string

const AUDITS AuditKeyType = "AUDITS"

// IDs Keys
var IdKeys = [...]string{"ID", "id", "Id"}

// Queries

const DELETE_Q = "DELETE"
const SELECT_ALL_Q = "SELECT *"

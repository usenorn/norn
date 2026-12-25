package issue

import (
	"context"
	"fmt"
	"regexp"
	"slices"
	"strings"

	"github.com/usenorn/norn/internal/entity"
)

var filterColumns = map[entity.IssueFilterField]string{
	entity.IssueFilterFieldTeam:          "i.team_id",
	entity.IssueFilterFieldState:         "i.state_id",
	entity.IssueFilterFieldStateCategory: "s.category",
	entity.IssueFilterFieldPriority:      "i.priority",
	entity.IssueFilterFieldStatus:        "i.status",
	entity.IssueFilterFieldAssignee:      "i.assignee_account_id",
	entity.IssueFilterFieldCreator:       "i.created_by_account_id",
	entity.IssueFilterFieldProject:       "i.project_id",
	entity.IssueFilterFieldCycle:         "i.cycle_id",
	entity.IssueFilterFieldCreatedAt:     "i.created_at",
	entity.IssueFilterFieldUpdatedAt:     "i.updated_at",
	entity.IssueFilterFieldDueOn:         "i.due_on",
	entity.IssueFilterFieldCompletedAt:   "i.completed_at",
	entity.IssueFilterFieldEstimate:      "i.estimate",
}

var sortColumns = map[entity.IssueSortField]string{
	entity.IssueSortFieldCreatedAt: "i.created_at",
	entity.IssueSortFieldUpdatedAt: "i.updated_at",
	entity.IssueSortFieldPriority:  priorityRank,
	entity.IssueSortFieldDueOn:     "i.due_on",
	entity.IssueSortFieldState:     "s.position",
	entity.IssueSortFieldEstimate:  "i.estimate",
	entity.IssueSortFieldRank:      "i.rank",
}

var nullableSorts = map[entity.IssueSortField]bool{
	entity.IssueSortFieldDueOn:    true,
	entity.IssueSortFieldEstimate: true,
}

const priorityRank = `array_position(ARRAY['urgent','high','medium','low','none'], i.priority)`

var groupKeys = map[entity.IssueGroupBy]string{
	entity.IssueGroupByState:         "i.state_id::text",
	entity.IssueGroupByStateCategory: "s.category",
	entity.IssueGroupByPriority:      "i.priority",
	entity.IssueGroupByAssignee:      "coalesce(i.assignee_account_id::text, '')",
	entity.IssueGroupByTeam:          "i.team_id::text",
	entity.IssueGroupByProject:       "coalesce(i.project_id::text, '')",
	entity.IssueGroupByCycle:         "coalesce(i.cycle_id::text, '')",
	entity.IssueGroupByLabel:         "coalesce(il.label_id::text, '')",
}

var groupColumns = map[entity.IssueGroupBy]string{
	entity.IssueGroupByState:         "i.state_id",
	entity.IssueGroupByStateCategory: "s.category",
	entity.IssueGroupByPriority:      "i.priority",
	entity.IssueGroupByAssignee:      "i.assignee_account_id",
	entity.IssueGroupByTeam:          "i.team_id",
	entity.IssueGroupByProject:       "i.project_id",
	entity.IssueGroupByCycle:         "i.cycle_id",
	entity.IssueGroupByLabel:         "il.label_id",
}

const groupLabelJoin = `
LEFT JOIN workspace_issue_labels il ON il.issue_id = i.id`

type builder struct {
	args []any
}

func (b *builder) bind(value any) string {
	b.args = append(b.args, value)

	return fmt.Sprintf("$%d", len(b.args))
}

func (b *builder) scope(scope entity.TeamScope, waiting bool) string {
	triage := decided
	if waiting {
		triage = stillWaiting
	}

	return fmt.Sprintf(
		"i.workspace_id = %s AND (%s::boolean IS TRUE OR i.team_id = ANY(%s::uuid[])) AND %s",
		b.bind(scope.WorkspaceID.String()),
		b.bind(scope.AllTeams),
		b.bind(teamIDs(scope)),
		triage,
	)
}

const (
	decided      = `i.triage_state IS DISTINCT FROM 'waiting'`
	stillWaiting = `i.triage_state = 'waiting'`
)

func (b *builder) where(scope entity.TeamScope, page entity.IssuePage, filter *entity.IssueFilter) string {
	clause := b.scope(scope, page.Waiting) + b.text(page.Text)

	if filter == nil || filter.Empty() {
		return clause
	}

	return clause + " AND " + b.node(*filter)
}

const matchesWords = `(%[1]s <> '' AND i.search_document @@ websearch_to_tsquery('english', %[1]s))
       OR (%[2]s <> '' AND i.search_document @@ to_tsquery('simple', %[2]s || ':*'))`

func (b *builder) text(query entity.SearchQuery) string {
	if query.Empty() {
		return ""
	}

	matches := fmt.Sprintf(matchesWords, b.bind(query.Stemmed), b.bind(query.Prefix))

	switch {
	case query.Reference != nil:
		matches += fmt.Sprintf(
			" OR (i.reference_key = %s AND i.number = %s)",
			b.bind(query.Reference.Key), b.bind(query.Reference.Number),
		)
	case query.Number > 0:
		matches += fmt.Sprintf(" OR i.number = %s", b.bind(query.Number))
	}

	return "\n  AND (" + matches + ")"
}

func (b *builder) node(filter entity.IssueFilter) string {
	switch {
	case len(filter.All) > 0:
		return b.join(filter.All, " AND ")
	case len(filter.Any) > 0:
		return b.join(filter.Any, " OR ")
	case filter.Not != nil:
		return "NOT " + b.node(*filter.Not)
	case filter.Leaf():
		return b.leaf(filter)
	default:
		return "TRUE"
	}
}

func (b *builder) join(branches []entity.IssueFilter, operator string) string {
	parts := make([]string, 0, len(branches))

	for _, branch := range branches {
		parts = append(parts, b.node(branch))
	}

	return "(" + strings.Join(parts, operator) + ")"
}

func (b *builder) leaf(filter entity.IssueFilter) string {
	switch filter.Field {
	case entity.IssueFilterFieldLabel:
		return b.labels(filter)
	case entity.IssueFilterFieldBlocked:
		return b.truth(blockedExists, filter.Op)
	case entity.IssueFilterFieldHasChildren:
		return b.truth(childrenExists, filter.Op)
	case entity.IssueFilterFieldIsChild:
		return b.truth("i.parent_issue_id IS NOT NULL", filter.Op)
	}

	column, known := filterColumns[filter.Field]
	if !known {
		return "FALSE"
	}

	return b.comparison(column, filter)
}

const blockedExists = `EXISTS (
    SELECT 1 FROM workspace_issue_relations r
    JOIN workspace_issues b ON b.id = r.source_issue_id
    JOIN workspace_workflow_states bs ON bs.id = b.state_id AND bs.team_id = b.team_id
    WHERE r.target_issue_id = i.id AND r.kind = 'blocks'
      AND b.status = 'active' AND bs.category IN ('not_started', 'active')
)`

const childrenExists = `EXISTS (
    SELECT 1 FROM workspace_issues ch WHERE ch.parent_issue_id = i.id AND ch.status = 'active'
)`

func (b *builder) truth(predicate string, op entity.IssueFilterOp) string {
	if op == entity.IssueFilterOpIsFalse {
		return "NOT (" + predicate + ")"
	}

	return "(" + predicate + ")"
}

func (b *builder) labels(filter entity.IssueFilter) string {
	exists := func(value string) string {
		return fmt.Sprintf(
			"EXISTS (SELECT 1 FROM workspace_issue_labels il WHERE il.issue_id = i.id AND il.label_id = %s::uuid)",
			b.bind(value),
		)
	}

	switch filter.Op {
	case entity.IssueFilterOpHasAll:
		parts := make([]string, 0, len(filter.Values))

		for _, value := range filter.Values {
			parts = append(parts, exists(value))
		}

		return "(" + strings.Join(parts, " AND ") + ")"

	case entity.IssueFilterOpHasNone:
		return fmt.Sprintf(
			"NOT EXISTS (SELECT 1 FROM workspace_issue_labels il WHERE il.issue_id = i.id AND il.label_id = ANY(%s::uuid[]))",
			b.bind(filter.Values),
		)

	default:
		return fmt.Sprintf(
			"EXISTS (SELECT 1 FROM workspace_issue_labels il WHERE il.issue_id = i.id AND il.label_id = ANY(%s::uuid[]))",
			b.bind(filter.Values),
		)
	}
}

func (b *builder) comparison(column string, filter entity.IssueFilter) string {
	cast := ""
	if kind, _ := filter.Field.Kind(); kind == "id" {
		cast = "::uuid"
	}

	switch filter.Op {
	case entity.IssueFilterOpIsSet:
		return column + " IS NOT NULL"

	case entity.IssueFilterOpIsNotSet:
		return column + " IS NULL"

	case entity.IssueFilterOpIs:
		return fmt.Sprintf("%s = %s%s", column, b.bind(filter.Values[0]), cast)

	case entity.IssueFilterOpIsNot:
		return fmt.Sprintf("(%s IS NULL OR %s <> %s%s)", column, column, b.bind(filter.Values[0]), cast)

	case entity.IssueFilterOpIn:
		return fmt.Sprintf("%s = ANY(%s%s)", column, b.bind(filter.Values), arrayCast(cast))

	case entity.IssueFilterOpNotIn:
		return fmt.Sprintf(
			"(%s IS NULL OR NOT (%s = ANY(%s%s)))",
			column, column, b.bind(filter.Values), arrayCast(cast),
		)

	case entity.IssueFilterOpBefore:
		return fmt.Sprintf("%s < %s::date", column, b.bind(filter.Values[0]))

	case entity.IssueFilterOpAfter:
		return fmt.Sprintf("%s > %s::date", column, b.bind(filter.Values[0]))

	case entity.IssueFilterOpOn:
		return fmt.Sprintf("%s::date = %s::date", column, b.bind(filter.Values[0]))

	case entity.IssueFilterOpEq:
		return fmt.Sprintf("%s = %s::integer", column, b.bind(filter.Values[0]))

	case entity.IssueFilterOpLt:
		return fmt.Sprintf("%s < %s::integer", column, b.bind(filter.Values[0]))

	case entity.IssueFilterOpGt:
		return fmt.Sprintf("%s > %s::integer", column, b.bind(filter.Values[0]))

	default:
		return "FALSE"
	}
}

func arrayCast(cast string) string {
	if cast == "" {
		return "::text[]"
	}

	return "::uuid[]"
}

func orderBy(sort []entity.IssueSort) string {
	return "ORDER BY " + sortTerms(sort)
}

func sortTerms(sort []entity.IssueSort) string {
	terms := make([]string, 0, len(sort)+1)

	for _, key := range sort {
		column := sortColumns[key.Field]
		direction := "ASC"

		if key.Descending {
			direction = "DESC"
		}

		if nullableSorts[key.Field] {
			direction += " NULLS LAST"
		}

		terms = append(terms, column+" "+direction)
	}

	terms = append(terms, "i.id "+tiebreak(sort))

	return strings.Join(terms, ", ")
}

func tiebreak(sort []entity.IssueSort) string {
	if len(sort) > 0 && !sort[0].Descending {
		return "ASC"
	}

	return "DESC"
}

func (b *builder) keyset(sort []entity.IssueSort, cursor *entity.IssueQueryCursor) string {
	if cursor == nil {
		return ""
	}

	if len(cursor.Keys) != len(sort) {
		return ""
	}

	if row := b.rowComparison(sort, cursor); row != "" {
		return row
	}

	rungs := make([]string, 0, len(sort)+1)
	equalities := make([]string, 0, len(sort))

	for i, key := range sort {
		column := sortColumns[key.Field]
		value := cursor.Keys[i]

		comparison := ">"
		if key.Descending {
			comparison = "<"
		}

		rungs = append(rungs, strings.Join(append(
			append([]string{}, equalities...),
			b.step(column, value, comparison, nullableSorts[key.Field]),
		), " AND "))

		equalities = append(equalities, b.sameAs(column, value))
	}

	rungs = append(rungs, strings.Join(append(
		append([]string{}, equalities...),
		fmt.Sprintf("i.id %s %s::uuid", stepComparison(tiebreak(sort)), b.bind(cursor.IssueID.String())),
	), " AND "))

	return "(" + strings.Join(rungs, ") OR (") + ")"
}

func (b *builder) rowComparison(sort []entity.IssueSort, cursor *entity.IssueQueryCursor) string {
	descending := sort[0].Descending

	for i, key := range sort {
		if nullableSorts[key.Field] || key.Descending != descending || cursor.Keys[i] == "" {
			return ""
		}
	}

	columns := make([]string, 0, len(sort)+1)
	values := make([]string, 0, len(sort)+1)

	for i, key := range sort {
		columns = append(columns, sortColumns[key.Field])
		values = append(values, b.bind(cursor.Keys[i]))
	}

	columns = append(columns, "i.id")
	values = append(values, b.bind(cursor.IssueID.String())+"::uuid")

	return fmt.Sprintf(
		"(%s) %s (%s)",
		strings.Join(columns, ", "),
		stepComparison(tiebreak(sort)),
		strings.Join(values, ", "),
	)
}

func stepComparison(direction string) string {
	if direction == "ASC" {
		return ">"
	}

	return "<"
}

func (b *builder) step(column, value, comparison string, nullable bool) string {
	if value == "" {
		return "FALSE"
	}

	compared := fmt.Sprintf("%s %s %s", column, comparison, b.bind(value))

	if !nullable {
		return "(" + compared + ")"
	}

	return "(" + compared + " OR " + column + " IS NULL)"
}

func (b *builder) sameAs(column, value string) string {
	if value == "" {
		return fmt.Sprintf("%s IS NULL", column)
	}

	return fmt.Sprintf("%s = %s", column, b.bind(value))
}

func (r *issueRepository) pageStatement(
	scope entity.TeamScope,
	page entity.IssuePage,
) (string, []any) {
	b := &builder{}

	sort, err := entity.NormalizedIssueSort(page.Sort)
	if err != nil {
		sort = entity.DefaultIssueSort()
	}

	where := b.where(scope, page, page.Filter) + b.legacy(page)

	if keyset := b.keyset(sort, page.QueryCursor); keyset != "" {
		where += " AND (" + keyset + ")"
	}

	limited := "\nWHERE " + where +
		"\n" + orderBy(sort) +
		"\nLIMIT " + b.bind(page.Limit)

	statement := "SELECT" + projected(page) + issueJoins + limited

	if sort[0].Field == entity.IssueSortFieldState {
		statement = "WITH chosen AS (\nSELECT i.id" + groupSource + limited + "\n)" +
			"\nSELECT" + projected(page) +
			"\nFROM chosen\nJOIN workspace_issues i ON i.id = chosen.id" + besideIssue +
			"\n" + orderBy(sort)
	}

	return statement, b.args
}

const groupSource = `
FROM workspace_issues i
JOIN workspace_workflow_states s ON s.id = i.state_id AND s.team_id = i.team_id`

// workspace_issues_state_fkey already pins a state to its issue's team. Repeating that here makes
// the planner multiply two selectivities that are really one and abandon the ordered index.
const seekSource = `
FROM workspace_issues i
JOIN workspace_workflow_states s ON s.id = i.state_id`

const tallySource = `
FROM workspace_issues i`

var readsState = regexp.MustCompile(`\bs\.`)

type seekColumn struct {
	column string
	cast   string
}

var seekColumns = map[entity.IssueGroupBy]seekColumn{
	entity.IssueGroupByState:    {column: "i.state_id", cast: "::uuid"},
	entity.IssueGroupByPriority: {column: "i.priority"},
	entity.IssueGroupByAssignee: {column: "i.assignee_account_id", cast: "::uuid"},
	entity.IssueGroupByTeam:     {column: "i.team_id", cast: "::uuid"},
	entity.IssueGroupByProject:  {column: "i.project_id", cast: "::uuid"},
	entity.IssueGroupByCycle:    {column: "i.cycle_id", cast: "::uuid"},
}

const groupedTail = `,
       r.group_key
FROM ranked r
JOIN workspace_issues i ON i.id = r.issue_id` + besideIssue + `
ORDER BY r.group_position, r.group_key`

func projected(page entity.IssuePage) string {
	switch {
	case page.Brief:
		return briefIssueColumns
	case page.MarkdownOnly:
		return markdownIssueColumns
	default:
		return issueColumns
	}
}

func groupedProjection(page entity.IssuePage) string {
	return "\nSELECT" + projected(page) + groupedTail
}

func matched(tallies []entity.IssueGroupTally) (int, []string, bool) {
	total := 0
	keys := make([]string, 0, len(tallies))
	ungrouped := false

	for _, tally := range tallies {
		if tally.Issues == 0 {
			continue
		}

		total += tally.Issues

		if tally.Key == "" {
			ungrouped = true

			continue
		}

		keys = append(keys, tally.Key)
	}

	return total, keys, ungrouped
}

var (
	newestWithin     = []entity.IssueSortField{entity.IssueSortFieldPriority, entity.IssueSortFieldDueOn}
	heldNewestWithin = []entity.IssueGroupBy{entity.IssueGroupByState, entity.IssueGroupByAssignee}
)

func seeksInIndexOrder(groupBy entity.IssueGroupBy, sort []entity.IssueSort) bool {
	if sort[0].Field == entity.IssueSortFieldRank {
		return true
	}

	return slices.Contains(heldNewestWithin, groupBy) &&
		len(sort) == 2 &&
		slices.Contains(newestWithin, sort[0].Field) && !sort[0].Descending &&
		sort[1].Field == entity.IssueSortFieldCreatedAt && sort[1].Descending
}

func (r *issueRepository) groupPageStatement(
	scope entity.TeamScope,
	page entity.IssuePage,
	groupBy entity.IssueGroupBy,
	tallies []entity.IssueGroupTally,
) (string, []any) {
	sort, err := entity.NormalizedIssueSort(page.Sort)
	if err != nil {
		sort = entity.DefaultIssueSort()
	}

	total, keys, ungrouped := matched(tallies)
	seek, seekable := seekColumns[groupBy]

	if seekable && seeksInIndexOrder(groupBy, sort) && total > entity.IssueGroupSeekFloor {
		return groupSeekStatement(scope, page, sort, seek, keys, ungrouped)
	}

	return groupWindowStatement(scope, page, sort, groupBy)
}

func groupWindowStatement(
	scope entity.TeamScope,
	page entity.IssuePage,
	sort []entity.IssueSort,
	groupBy entity.IssueGroupBy,
) (string, []any) {
	b := &builder{}
	column := groupColumns[groupBy]
	terms := sortTerms(sort)
	where := b.where(scope, page, page.Filter) + b.legacy(page)

	source := tallySource
	if readsState.MatchString(column + terms + where) {
		source = groupSource
	}

	if groupBy == entity.IssueGroupByLabel {
		source += groupLabelJoin
	}

	statement := "WITH positioned AS (" +
		"\nSELECT i.id AS issue_id, " + column + " AS held," +
		"\n       row_number() OVER (PARTITION BY " + column +
		" ORDER BY " + terms + ") AS group_position" +
		source +
		"\nWHERE " + where +
		"\n), ranked AS (" +
		"\nSELECT issue_id, coalesce(held::text, '') AS group_key, group_position" +
		"\nFROM positioned" +
		"\nWHERE group_position <= " + b.bind(page.PerGroup) +
		"\nORDER BY group_position, group_key" +
		"\nLIMIT " + b.bind(page.Limit) +
		"\n)" + groupedProjection(page)

	return statement, b.args
}

// Ranking a whole workspace to keep fifty rows a column reads and sorts every issue in it. When
// the tallies say the match is that large, each column's head is read straight off the index that
// already holds it in order, and the cost follows the page instead of the workspace.
func groupSeekStatement(
	scope entity.TeamScope,
	page entity.IssuePage,
	sort []entity.IssueSort,
	seek seekColumn,
	keys []string,
	ungrouped bool,
) (string, []any) {
	b := &builder{}

	held := b.bind(keys)
	where := b.where(scope, page, page.Filter) + b.legacy(page)
	perGroup := b.bind(page.PerGroup)

	head := func(belongs string) string {
		return "CROSS JOIN LATERAL unnest(ARRAY(" +
			"\n  SELECT i.id" +
			seekSource +
			"\n  WHERE " + where + " AND " + belongs +
			"\n  ORDER BY " + sortTerms(sort) +
			"\n  LIMIT " + perGroup +
			"\n)) WITH ORDINALITY AS head(issue_id, group_position)"
	}

	heads := "\nSELECT head.issue_id, held.raw AS group_key, head.group_position" +
		"\nFROM unnest(" + held + "::text[]) AS held(raw)" +
		"\n" + head(seek.column+" = held.raw"+seek.cast)

	if ungrouped {
		heads += "\nUNION ALL" +
			"\nSELECT head.issue_id, '' AS group_key, head.group_position" +
			"\nFROM (SELECT 1) AS nobody" +
			"\n" + head(seek.column+" IS NULL")
	}

	statement := "WITH heads AS (" + heads +
		"\n), ranked AS (" +
		"\nSELECT issue_id, group_key, group_position" +
		"\nFROM heads" +
		"\nORDER BY group_position, group_key" +
		"\nLIMIT " + b.bind(page.Limit) +
		"\n)" + groupedProjection(page)

	return statement, b.args
}

func (b *builder) legacy(page entity.IssuePage) string {
	clause := ""

	if len(page.Statuses) > 0 {
		clause += fmt.Sprintf(" AND i.status = ANY(%s::text[])", b.bind(statusNames(page.Statuses)))
	}

	if page.CycleID != nil {
		clause += fmt.Sprintf(" AND i.cycle_id = %s::uuid", b.bind(page.CycleID.String()))
	}

	if page.ProjectID != nil {
		clause += fmt.Sprintf(" AND i.project_id = %s::uuid", b.bind(page.ProjectID.String()))
	}

	return clause
}

func tallyStatement(
	scope entity.TeamScope,
	page entity.IssuePage,
	key string,
	groupBy entity.IssueGroupBy,
) (string, []any) {
	b := &builder{}
	where := b.where(scope, page, page.Filter) + b.legacy(page)

	joins := tallySource
	if readsState.MatchString(key + where) {
		joins = groupSource
	}

	if groupBy == entity.IssueGroupByLabel {
		joins += groupLabelJoin
	}

	return "SELECT " + key + ", " + tallyExpression + joins + "\nWHERE " + where + "\nGROUP BY " + groupColumns[groupBy] + "\nORDER BY 1", b.args
}

const tallyExpression = "count(*)"

func (r *issueRepository) TallyByGroup(
	ctx context.Context,
	scope entity.TeamScope,
	page entity.IssuePage,
	groupBy entity.IssueGroupBy,
) ([]entity.IssueGroupTally, error) {
	key, known := groupKeys[groupBy]
	if !known {
		return nil, entity.ErrIssueGroupUnknown
	}

	statement, args := tallyStatement(scope, page, key, groupBy)

	rows, err := r.db.Querier(ctx).QueryContext(ctx, statement, args...)
	if err != nil {
		return nil, fmt.Errorf("tally issues by group: %w", err)
	}

	defer func() { _ = rows.Close() }()

	tallies := make([]entity.IssueGroupTally, 0)

	for rows.Next() {
		var tally entity.IssueGroupTally

		if err := rows.Scan(&tally.Key, &tally.Issues); err != nil {
			return nil, fmt.Errorf("scan group tally: %w", err)
		}

		tallies = append(tallies, tally)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate group tallies: %w", err)
	}

	return tallies, nil
}

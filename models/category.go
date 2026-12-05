package models

type CategoryKind string

const (
	IncomeCategory  CategoryKind = "income"
	ExpenseCategory CategoryKind = "expense"
	// OwnerCategory is money between the company and its owner, which is in neither its revenue nor its expenses.
	OwnerCategory   CategoryKind = "owner"
	NeutralCategory CategoryKind = "neutral"
)

// Category is what the money of a transaction was for.
type Category string

const (
	ClientRevenue     Category = "client_revenue"
	SalesAndRoyalties Category = "sales_and_royalties"
	Rewards           Category = "rewards"
	OtherIncome       Category = "other_income"

	Software          Category = "software"
	Hosting           Category = "hosting"
	ContractServices  Category = "contract_services"
	Marketing         Category = "marketing"
	BankFees          Category = "bank_fees"
	FormationAndLegal Category = "formation_and_legal"
	RegisteredAgent   Category = "registered_agent"
	StateFees         Category = "state_fees"
	Accounting        Category = "accounting"
	Equipment         Category = "equipment"
	OfficeExpenses    Category = "office_expenses"
	Rent              Category = "rent"
	Utilities         Category = "utilities"
	Insurance         Category = "insurance"
	Travel            Category = "travel"
	Entertainment     Category = "entertainment"
	Salary            Category = "salary"
	CostOfGoodsSold   Category = "cost_of_goods_sold"
	Investments       Category = "investments"
	Tax               Category = "tax"
	General           Category = "general"
	Refund            Category = "refund"

	OwnerContribution  Category = "owner_contribution"
	OwnerLoan          Category = "owner_loan"
	OwnerWithdrawal    Category = "owner_withdrawal"
	OwnerLoanRepayment Category = "owner_loan_repayment"
	OwnerReimbursement Category = "owner_reimbursement"

	Cash Category = "cash"
)

type CategoryDetails struct {
	Value Category     `json:"value"`
	Label string       `json:"label"`
	Kind  CategoryKind `json:"kind"`
	// Type is the only way that its money goes, unless it may go either way.
	Type TransactionType `json:"type"`
}

// Categories are in the order of the profit and loss statement.
var Categories = []CategoryDetails{
	{ClientRevenue, "Client revenue", IncomeCategory, MoneyIn},
	{SalesAndRoyalties, "Sales and royalties", IncomeCategory, MoneyIn},
	{Rewards, "Rewards", IncomeCategory, MoneyIn},
	{OtherIncome, "Other income", IncomeCategory, MoneyIn},

	{Software, "Software and web hosting", ExpenseCategory, MoneyOut},
	{Hosting, "Hosting and infrastructure", ExpenseCategory, MoneyOut},
	{ContractServices, "Contract services", ExpenseCategory, MoneyOut},
	{Marketing, "Marketing", ExpenseCategory, MoneyOut},
	{BankFees, "Bank and payment fees", ExpenseCategory, MoneyOut},
	{FormationAndLegal, "Formation and legal", ExpenseCategory, MoneyOut},
	{RegisteredAgent, "Registered agent", ExpenseCategory, MoneyOut},
	{StateFees, "State fees", ExpenseCategory, MoneyOut},
	{Accounting, "Accounting and professional services", ExpenseCategory, MoneyOut},
	{Equipment, "Equipment", ExpenseCategory, MoneyOut},
	{OfficeExpenses, "Office expenses", ExpenseCategory, MoneyOut},
	{Rent, "Rent", ExpenseCategory, MoneyOut},
	{Utilities, "Utilities", ExpenseCategory, MoneyOut},
	{Insurance, "Insurance", ExpenseCategory, MoneyOut},
	{Travel, "Travel", ExpenseCategory, MoneyOut},
	{Entertainment, "Entertainment", ExpenseCategory, MoneyOut},
	{Salary, "Salary", ExpenseCategory, MoneyOut},
	{CostOfGoodsSold, "Cost of goods sold", ExpenseCategory, MoneyOut},
	{Investments, "Investments", ExpenseCategory, MoneyOut},
	{Tax, "Tax", ExpenseCategory, MoneyOut},
	{General, "General", ExpenseCategory, MoneyOut},
	// A refund isn't revenue, but takes back an expense...
	{Refund, "Refund of an expense", ExpenseCategory, MoneyIn},

	{OwnerContribution, "Owner contribution", OwnerCategory, MoneyIn},
	{OwnerLoan, "Loan from the owner", OwnerCategory, MoneyIn},
	{OwnerWithdrawal, "Owner withdrawal", OwnerCategory, MoneyOut},
	{OwnerLoanRepayment, "Loan repaid to the owner", OwnerCategory, MoneyOut},
	{OwnerReimbursement, "Reimbursement to the owner", OwnerCategory, MoneyOut},

	{Cash, "Cash", NeutralCategory, ""},
}

func (c Category) Details() CategoryDetails {
	for _, details := range Categories {
		if details.Value == c {
			return details
		}
	}

	return CategoryDetails{Value: c, Label: string(c)}
}

func (c Category) Label() string {
	return c.Details().Label
}

// Allows is whether its money may go that way.
func (c Category) Allows(kind TransactionType) bool {
	details := c.Details()

	return kind != Transfer && details.Kind != "" && (details.Type == "" || details.Type == kind)
}

func CategoryValues() []Category {
	values := make([]Category, len(Categories))
	for i, details := range Categories {
		values[i] = details.Value
	}

	return values
}

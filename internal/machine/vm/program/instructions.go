package program

const (
	OP_APUSH            = byte(iota + 1)
	OP_BUMP             // <value_to_bump: any> <any>*N <int N> => <any>*N <value_to_bump>
	OP_DELETE           // <value: not funding>
	OP_IADD             // <number> + <number> => <number>
	OP_ISUB             // <number> - <number> => <number>
	OP_PRINT            // <any>
	OP_FAIL             //
	OP_ASSET            // <asset | monetary | funding> => <asset>
	OP_MONETARY_NEW     // <asset> <number> => <monetary>
	OP_MONETARY_ADD     // <monetary> + <monetary> => <monetary>   // panics if not same asset
	OP_MONETARY_SUB     // <monetary> - <monetary> => <monetary>   // panics if not same asset
	OP_MAKE_ALLOTMENT   // <portion>*N <int N> => <allotment(N)>
	OP_TAKE_ALL         // <source: account> <overdraft: monetary> => <funding>
	OP_TAKE_ALWAYS      // <source: account> <monetary> => <funding>   // takes amount from account unconditionally
	OP_TAKE             // <funding> <monetary> => <remaining: funding> <taken: funding> // fails with EXIT_INSUFFICIENT_FUNDS if not enough
	OP_TAKE_MAX         // <funding> <monetary> => <missing: monetary> <remaining: funding> <taken: funding> // Doesn't fail on insufficient funds. Either missing or remaining is zero.
	OP_FUNDING_ASSEMBLE // <funding>*N <int N> => <funding> (first has highest priority)
	OP_FUNDING_SUM      // <funding> => <funding> <sum: monetary>
	OP_FUNDING_REVERSE  // <funding> => <funding>
	OP_REPAY            // <funding>
	OP_ALLOC            // <monetary> <allotment(N)> => <monetary>*N
	OP_SEND             // <funding> <account>
	OP_TX_META          //
	OP_ACCOUNT_META     //
	OP_SAVE
)

func OpcodeName(op byte) string { _ = "STUB: not implemented"; return "" }

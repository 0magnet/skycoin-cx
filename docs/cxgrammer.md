this is first draft

The CX grammar is defined in two yacc files, [t2-cx-compiler-declarations-parser/cxpartialparsing.y](../t2-cx-compiler-declarations-parser/cxpartialparsing.y) for the first pass and [t2-cx-compiler-function-bodies-parser/parsingcompletor.y](../t2-cx-compiler-function-bodies-parser/parsingcompletor.y) for the second.

cx grammer is used to generate cx parser which is used to generate program ast.

`make build-parser` passes them to goyacc to regenerate the parsers:

```
go tool goyacc -o t2-cx-compiler-declarations-parser/partial-parser-yacc.go -v /dev/null t2-cx-compiler-declarations-parser/cxpartialparsing.y
go tool goyacc -o t2-cx-compiler-function-bodies-parser/full-parser-yacc.go -v /dev/null t2-cx-compiler-function-bodies-parser/parsingcompletor.y
```


cx grammer is defined 

declarations of variable

rules of action 

functions



cx grammer consists of two things 

BNF grammar  - > action

Whenever a particular BNF grammar rule is recognized, the action describes what to do is perform on current token. 

For example

function_declaration:
                function_header function_parameters compound_statement
                {
			actions.FunctionDeclaration($1, $2, nil, $3)



if we found grammer function_declaration at the time of parsing then its corresponding action is perform 
actions.FunctionDeclaration()

All CX actions are defined in [t2-cx-compiler-syntax-tree-builder](../t2-cx-compiler-syntax-tree-builder).


at the end of SourceStringsParse() we get complete CXProgram as object.


 
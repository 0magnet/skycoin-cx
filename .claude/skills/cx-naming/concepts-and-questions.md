# Core concepts and test questions

Taken from Synth's group messages of 2026-11-19 to 2026-12-29. The number
after each concept is the message it comes from. The wording of the concepts
and of the questions is ours. Correct it where it is wrong.

## Core concepts

| Concept | Meaning | Messages |
|---|---|---|
| C1 | OF WHAT. A name says which thing it belongs to. "The wrapper OF WHAT", "record of what", "cache of what". | 1181, 1195, 1530, 1594 |
| C2 | SPECIFIC KIND. A name says which kind of thing it is. "what kind of tool? tool for what?" | 1257, 605, 608 |
| C3 | GROUNDED. A name points at something that exists in the code or in the machine. | 372, 787, 7038, 7040, 2090, 2091 |
| C4 | COMMON PREFIX. Related names start with the same words, from general to specific, so they sort together. | 129, 136, 1270, 6381 |
| C5 | SYSTEM IN THE PREFIX. The prefix names the project and the system. | 1177, 6394 |
| C6 | NOUN OR VERB. A noun is data and a verb is an operation on data. One name is never both. | 254, 1388, 6770 |
| C7 | OBJECT, VERB, INFORMATION. A function name and a command name start with the object, then the verb, then what the verb needs. Fof and Fon are ends of source file names, for the functions of one object, and never of a function name. | 183, 2138, 2026-12-30 |
| C8 | ACTOR AND OBJECT. An operation says who performs it and what it is performed on. | 763, 2006, 2012, 2016 |
| C9 | WHAT THE MACHINE DOES. The word is the real operation, such as ENCODE and DECODE, not a word from a product. | 2004 |
| C10 | ONE NAME, ONE THING. One command does one thing. No overloading. | 1965, 1971 |
| C11 | NO REPEATED WORDS. A word that adds nothing is removed. | 229, 2012 |
| C12 | STATE IN A STATE STRUCT. State lives in a state struct. It holds managers, a manager holds the array of objects, a Gid names one object. | 54, 183, 785, 6772, 2107 |
| C13 | SEPARATE CONCEPTS, SEPARATE NAMES. Global and instance, current and historical, local and remote are different things with different names. | 1710, 2016, 6772 |

## Questions

A name passes when every question that applies has a clear answer from the
name alone.

| Question | Concept | Result |
|---|---|---|
| Q1 "Of what?" Can a reader still ask it? | C1 | If yes, it fails. |
| Q2 "What kind?" Does the name exclude the other kinds? | C2 | If no, it fails. |
| Q3 Which struct, field, function or file does each word point at? | C3 | A word without an answer fails. |
| Q4 Does it sort next to the names it belongs to? | C4 | If no, it fails. |
| Q5 Do the first words name the project and the system? | C5 | If no, it fails. |
| Q6 Is it data or an operation? | C6 | If it can be both, it fails. |
| Q7 Function or command only: is the order object, verb, information? Can somebody who hears the name say who does what to what? Does the name end without Fof and Fon? | C7 | If no, it fails. |
| Q8 Operation only: who does it, and on which object? | C8 | A missing one fails. |
| Q9 Does the machine really do what the verb says? | C9 | If no, it fails. |
| Q10 Does it name exactly one thing? Is there an "and" in its description? | C10 | An "and" fails. |
| Q11 Can a word be removed without losing meaning? | C11 | If yes, remove it. |
| Q12 Does it hold state? Then where are its state struct, its manager and its Gid? | C12 | A missing one fails. |
| Q13 Could a second thing, such as a remote or a historical one, take the same name? | C13 | If yes, it fails. |

## Rejected names and the question they fail

| Name | Question | Why |
|---|---|---|
| response, model | Q1, Q9 | the model of what, and the machine decodes tokens |
| system text | Q1 | text of what |
| continue | Q1, Q8 | what continues |
| recording | Q1, Q6 | recording of what, and a noun or a verb |
| cx-host | Q1 | host of what. It hosts the ABI. |
| image-run_start | Q3, Q6 | an image of what, and run is a noun and a verb |
| row | Q1, Q3 | row of what |
| CxAbiHostServerProcess | Q2, Q11 | "process" is a banned word and adds nothing |
| CxAbiHostServerAgentHost | Q12 | it holds state but the name does not say state |

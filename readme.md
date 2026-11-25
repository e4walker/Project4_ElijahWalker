Elijah Walker - COMP 415

This program is designed to store specified data from excel spreadsheets into sqlite database tables. To use it, simply run the go program, ensuring that the proper excel sheets are within the directory of the program. When running the program, give it time. Depending on the machine, it may take some time to get through all the data. When the program finishes with a specific table, it will print a message showing it is finished and how many entries exist in that table.

When inserting data, the instructions made no specific mention as whether to include all or some of the data. To save tedious effort, I decided to include only the few columns of data I found to be most relevant (along with an id column for the non-state tables), as opposed to every single one (but let me know if this was wrong).

I also decided to split rent and home data into two tables, for clarity and easier accessibility.

One oddity I noticed had to do with the place names for the homepriceindex sheet. Sometimes it would be formatted with a state code, other times there would be no state code, and sometimes there would be multiple state codes, which required this field to have several different checks applied to it to consistently get the state code.

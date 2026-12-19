# but

but (lowercase) stands for backup util and is a simple tool for creating backups of directories (with eventually more features).

## Commit message style

Commit messages must follow this format:

```text
type: description
```

### Commit types

| Type | Usage |
|---|---|
| `add` | Adding a feature, file or function |
| `remove` | Removing a feature, file or function |
| `change` | Changing an existing feature, file or function |
| `fix` | Fixing a bug or issue |

### Formatting rules

- Use lowercase for the commit type and description, except when preserving the correct capitalization of file names.
- Separate the type and description with `: `.
- Do not end commit messages with a period.
- Keep descriptions short and clear.
- Use the correct file name and capitalization when referencing a file.

### Capitalization rules

- Always write the project name as `but`, never `But` or `BUT`.
- Use lowercase for commit types and descriptions.
- Preserve the correct capitalization of file names and extensions.
- Always use lowercase for names in descriptions, including proper names.
- Do not capitalize words unnecessarily.

### Examples

**Good:**
```text
add: add uninstaller
remove: remove unused function
change: update backup logic
fix: fix cli crash
change: update README.md
```

**Bad:**
```text
Add: Add uninstaller.
add - add uninstaller
FIX: fix cli crash
change: update readme.md
change: Update README.md
```

## Branch naming style

Branch names must follow this format:

```text
type/description
```

### Branch types

| Type | Usage |
|---|---|
| `feature` | Adding a feature or functionality |
| `fix` | Fixing a bug or issue |
| `change` | Changing existing functionality |
| `remove` | Removing a feature, file or function |
| `docs` | Documentation changes |
| `refactor` | Restructuring code without changing functionality |
| `test` | Adding or changing tests |
| `chore` | Repository maintenance and configuration changes |

### Formatting rules

- Use lowercase for the branch type and description, except when preserving the correct capitalization of file names.
- Separate the type and description with `/`.
- Use hyphens to separate words in descriptions.
- Keep descriptions short and clear.
- Use the correct file name and capitalization when referencing a specific file.

### Capitalization rules

- Use lowercase for branch types and descriptions.
- Preserve the correct capitalization of file names and extensions.
- Always use lowercase for names in descriptions, including proper names.
- Do not capitalize words unnecessarily.
- Always write the project name as `but`.

### Examples

**Good:**
```text
feature/backup-creation
fix/cli-crash
change/backup-logic
remove/unused-function
docs/update-readme
refactor/database
test/backup-creation
change/README.md
chore/update-pip
chore/initial-files
```

**Bad:**
```text
Feature/BackupCreation
fix-cli-crash
CHANGE/backup-logic
docs/Update-README
chore/ update-pip
docs/update-readme.MD
chore/update-Pip
```

## Pull request style

Pull request titles must follow this format:

```text
type: description
```

### Pull request types

| Type | Usage |
|---|---|
| `add` | Adding a feature, file or function |
| `remove` | Removing a feature, file or function |
| `change` | Changing an existing feature, file or function |
| `fix` | Fixing a bug or issue |

When creating a pull request, assign the label that matches the pull request type.

### Formatting rules

- Use lowercase for the pull request type and description, except when preserving the correct capitalization of file names.
- Separate the type and description with `: `.
- Keep titles short and clear.
- Use the correct file name and capitalization when referencing a file.
- The pull request body must contain the following sections:
  - **Description:** A clear description of the changes made, written in complete and grammatically correct sentences.
  - **Reason:** An explanation of why the changes were made, written in complete and grammatically correct sentences.
- Include testing information when applicable.
- Link related issues when applicable.

### Capitalization rules

- Use lowercase for pull request types and descriptions.
- Preserve the correct capitalization of file names and extensions.
- Always use lowercase for names in descriptions, including proper names.
- Do not capitalize words unnecessarily.
- Always write the project name as `but`.

### Examples

**Good title:**
```text
add: add backup creation
fix: fix cli crash
change: update backup logic
remove: remove unused function
docs: update README.md
```

**Bad title:**
```text
Add: Add backup creation.
FIX: fix cli crash
change - update backup logic
docs: update readme.md
add: Add backup Creation
```

**Good pull request body:**

- Description and reason should be bold text.

**Description**

Added basic directory backup creation. The tool can now copy a selected directory to a specified destination.

**Reason**

This introduces the core functionality of `but` and provides the foundation for future backup features.

**Bad pull request body:**

**Description**

added backup stuff

**Reason**

needed it

## Acknowledgements

Thanks to [Reece Turner](https://github.com/Centurion774477) for making a [pull request in the old GitHub repository](https://github.com/wak6817/but-old/pull/21). It gave me the inspiration to continue working on this project!

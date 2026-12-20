# Product concepts and implementation decisions

The workflow below is the product brief. Authentication and secret handling use the implementation decisions recorded in [docs/security.md](docs/security.md) and [docs/secrets-implementation.md](docs/secrets-implementation.md): the browser uses OPAQUE registration/login, not raw-password API routes; the browser and CLI use the same portable client identity; and secret snapshots are encrypted in the client. Password change/recovery is not currently available. The account menu does not promise a password-update action. The current web editor accepts a JSON object of string values per environment, and history previews prior snapshots; key-level diffs are not yet shown.



here we will provide just a docker image to people with an instruction doc.

what's the process of use:
when deploying the image deployer will use an env containing a master key. others db values like name, pass, user etc. 


here after deploy. from web first signup will be visible asking the master key. then super admin will be signed up with name, email and pass. then he will be go to the home. there will be a list of projects (for the first time no project will be shown). here a button will be available to create project. also user will be available in the right upper corner (just a user icon, clicking the icon super admin will have seen his name and email, update password option, logout).

he will create project with project name (inside a project slug will be created also and stored in db). then from the project he can invite people with email and role, this will generate a link to join, this link will have a code attached to it. link can be copied. three roles will be available (admin, editor, viewer), here admin means project admin. later project admin can invite people to this project with same invitation link. one project member can't see other projects or project data, also can't perform any operation to other projects.

here when using the invitation link user will be on signup page. here his mail will be shown and the code, those can;t be changed. his will put his name and password. then he will redireect to the home, see the projects invited him.

there will be login page, where user will give email and password to login. but for signup the code will be checked it that are in db or not, and that code match with the email or not.


here only super admin can create projects.
super admin should not be in the project member list



the concepts on secret management:

the data will be encrypted in database. all secret data will be encrypted.
here add a tab in each project 'Secrets' left of Members. here secret will be stored in different environments like prod, staging, dev etc. and for each env key and values will be added. and there will be option to view history, who added the key, who updates and when updated, and what was previous. i means all log history. also there should be able to go back. use the best security mode to encrypt the data.

here for cli. using the cli, user should login, pull, push, pull and save in a file
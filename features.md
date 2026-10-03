this project is about secret manager for developers. this is self hosted, simple and easy to use service. also this is free to use for anyone.
this service will give web service with cli access.


this will have three services: backend, frontend, cli.



features:


signup and sign-in:
when hosting keep a secret key in env. this key will be required when signup as a super admin from the web or cli. signup can be done only one time and that by only the super admin. other users will be added through invitation link or code. until the super admin signup no one can access anything from this.

if anyone tries to any page or from cli, it will forbid with 'No access'.

super admin signup flow:
it will first ask a code, if the code is the super admin code, then ask email and password. then it will ask to create a organization with just a name. that's it. then the super admin will enter in the dashboard. if the code fails to valid, then it will say, 'wrong code, check again'.

for other signup:
for other user, if he use the code that was attached with the invitation link, then his name will be asked and a password, no email will be asked, after giving name he will see the dashnboard. if he is not set as a member of any project, he will see empty dashboard.

project creation:
super admin will create project, with name, nothing else, each project will also have a unique slug.

invitation:
super admin will invite members with email from add members button. in add member, email will be asked just, nothing else, then a unique code will generate as a invitaiton code. also a link will be shown to copy attached with the code.

set project admin:
each project will have at least one admin. super admin will set that, and this project admin can then set another user as admin, or can add members only to this project. project admin will have only control over that project, he can't access or update other projects data, if he is not member or admin of that project also.

invitaiton from project:
invitation from project will also ask the role for that member. three roles: admin, can update and view, can view only. this role is for  the secret only. if anyone joins with invitation he will directly see the projects he is member of.

secret management:
under a project, only project admin can create folders, like prod, staging, dev. and under this folder he can add files, like .env.backend. other member who can edit can only edit the env, can't create folder or file.
there will be options to add env, 1. one by one add, 2. choose env file, 3. paste env. also there will be option to update a value or add new key or delete key. there will have undo feature if user make mistake when update, delete or add.

encryption:
here every keys will be stored in encrypted, when a value added in web, then it will be encrypted first then stored, then when fetch it will be uncrypted when seen. also using cli when sending to cloud it will be encrypted first then will be sent through internet.



cli:
login: it will ask the email and then password.

signup: it will ask the code, then name, then password to set.

get -p {project_name_slug} -e {prod or dev like this} -f {file_path_where_the_env_will_be_store. it will delete previous data in that file and update with what cloud has}

add -p {project_name_slug} -e {prod or dev like this} -k {key} -v {value}   -> it will first show it any value already exist for that key and then ask to confirm to update.

get -p {project_name_slug} -e {prod or dev like this} -k (key_to_see value in terminal)

get -p {project_name_slug} -e {prod or dev like this}   -> this is to see all key value in terminal

add -p {project_name_slug} -e {prod or dev like this} -f {file path of env that will be stored in cloud file. it will remove the previous env and update with this files data. it wil ask to confirm when pushing}

logout: it will remove the login session from local machine.


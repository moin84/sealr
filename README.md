


here i am going to build a project for secret management like env. 

this will be self hosted, and just docker image will be shared publicly to use this app.

also there will be cli to pull or push env. and for any update there will be history that who and what has been updated with time with previous data, with go back.

there will be rbac, but for now, no rbac will be applied to the project

there will be frontend, but for now, no frontend also, just backend and cli.

this management should be most secure and encrypted.



the flow:

there will be one super admin and his account will be created with cli command. there will be a cli command to create the super admin with adding a master key and email and password. when deploy, a key will in a file and this key will be store in db. then remove the file from there. postgres will be used for persistant data store. if already there is a super admin inside the db, then with the cli command it will ask first if the user want to update the super admin or not. if yes then email or password can be updated.

the image should be small and it should take very less memory and cpu if possible.

for now just do this.



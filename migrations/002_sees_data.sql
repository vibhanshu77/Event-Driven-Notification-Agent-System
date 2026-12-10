insert into notifications (recipient, channel, template_id, payload, status) 
values
 	('vibhanshu.verma@capgemini.com', 'email', 'welcome_email', '{"first_name":"Vibhanshu", "last_name":"verma"}', 'delivered'),
 	('+918864964514', 'sms', 'otp verification', '{"otp":"5432"}', 'failed'),
 	('user1', 'in_app','request', '{"sender":"shiv"}', 'pending');
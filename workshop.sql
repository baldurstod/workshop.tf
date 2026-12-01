CREATE TABLE published_files (
	id SERIAL,
	publishedfileid TEXT PRIMARY KEY,
	creator TEXT NOT NULL,
	title TEXT NOT NULL,
	time_created TIMESTAMPTZ NOT NULL,
	time_updated TIMESTAMPTZ NOT NULL,
	tags text[] NOT NULL,
	file_size BIGINT NOT NULL,
	file_url TEXT NOT NULL,
	preview_url TEXT NOT NULL,
	subscriptions BIGINT NOT NULL,
	creator_appid BIGINT NOT NULL,
	consumer_appid BIGINT NOT NULL,
	disabled BOOLEAN DEFAULT false,
	detail JSONB NOT NULL
);

CREATE TABLE uploaded_files (
	id SERIAL,
	publishedfileid TEXT NOT NULL,
	style INTEGER NOT NULL,
	title TEXT NOT NULL,
	time_uploaded TIMESTAMPTZ NOT NULL,
	time_updated TIMESTAMPTZ NOT NULL,
	disabled BOOLEAN DEFAULT false,
	PRIMARY KEY (publishedfileid, style)
);

CREATE TABLE cocreators (
	id SERIAL,
	publishedfileid TEXT NOT NULL,
	creator TEXT NOT NULL,
	time_updated TIMESTAMPTZ NOT NULL,
	PRIMARY KEY (publishedfileid, creator)
);

select a.publishedfileid from uploaded_files as a left outer join published_files as b on a.publishedfileid = b.publishedfileid;
select count(*) from uploaded_files;
select count(*) from uploaded_files as a left outer join published_files as b on a.publishedfileid = b.publishedfileid where b.title is not null;
select a.publishedfileid from uploaded_files as a left outer join published_files as b on a.publishedfileid = b.publishedfileid where b.title is not null;

update uploaded_files as a set title = (select title from published_files where publishedfileid = a.publishedfileid)
where publishedfileid in (select a.publishedfileid from uploaded_files as a left outer join published_files as b on a.publishedfileid = b.publishedfileid where b.title is not null);

select count(*) from (select publishedfileid  from cocreators group by publishedfileid);

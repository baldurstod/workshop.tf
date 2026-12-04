##################################################################
# This script reads a tar file and upload all the items in it
##################################################################

import tarfile
import time
import numpy as np
import re
import json
import requests
import base64

local = False

def upload(creator, publishedfileid, filename, filecontent, time_uploaded):
    b = base64.b64encode(filecontent)  # bytes
    base64_str = b.decode("utf-8")  # convert bytes to string

    if local:
        url = "https://workshop.localhost:17870/api"
    else:
        url = "https://staging.workshop.tf:17870/api"

    myobj = {
        "action": "upload-item2",
        "version": 1,
        "params": {
            "creator": creator,
            "publishedfileid": publishedfileid,
            "style": 0,
            "filename": filename,
            "file": base64_str,
            "time_uploaded": time_uploaded,
        },
    }

    x = requests.post(url, json=myobj, verify=not local)
    print(x)

tar = tarfile.open(
    "########### TAR PATH ###########",
    "r:gz",
)
count = 0
files = {}
for member in tar.getmembers():
    if member.isdir() or not member.name.endswith(".zip"):
        continue
    i = member.name.rfind("/")
    formatted_time = time.strftime("%Y-%m-%d %H:%M:%S", time.gmtime(member.mtime))
    count = count + 1

    x = re.search(r"/(\d*)/(\d*)/([^/]*)$", member.name)
    creator = x[1]
    publishedfileid = x[2]
    filename = x[3]
    print(count, creator, publishedfileid, filename)

    if publishedfileid in files:
        # Item already exist: override date
        if member.mtime > files[publishedfileid]:
            continue
    files[publishedfileid] = member.mtime
    f = tar.extractfile(member)
    content = f.read()
    upload(creator, publishedfileid, filename, content, member.mtime)

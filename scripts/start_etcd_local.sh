source ~/.etcd_cfg1

iptables -I INPUT -p tcp --dport 2379 -j ACCEPT
iptables -I INPUT -p tcp --dport 2380 -j ACCEPT
iptables -I INPUT -p tcp --dport 2479 -j ACCEPT
iptables -I INPUT -p tcp --dport 2480 -j ACCEPT

../bin/etcd --data-dir=${ETCD_DATA_DIR} \
	--name ${THIS_NAME} \
	--initial-advertise-peer-urls ${THIS_URL_PEER} \
	--listen-peer-urls ${THIS_URL_PEER} \
	--advertise-client-urls ${THIS_URL_CLIENT} \
	--listen-client-urls ${THIS_URL_CLIENT} \
	--initial-cluster ${CLUSTER} \
	--initial-cluster-state ${CLUSTER_STATE} \
	--initial-cluster-token ${TOKEN}

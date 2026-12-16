package remotedata

import (
	"encoding/json"
	"time"

	"github.com/Kameleoon/client-go/v3/logging"
	"github.com/Kameleoon/client-go/v3/managers/data"
	"github.com/Kameleoon/client-go/v3/network"
	"github.com/Kameleoon/client-go/v3/storage"
	"github.com/Kameleoon/client-go/v3/types"
)

type RemoteDataManager interface {
	GetData(key string, timeout ...time.Duration) ([]byte, error)
	GetVisitorData(
		visitorCode string,
		filter types.RemoteVisitorDataFilter,
		addData bool,
		fetchPolicy types.FetchPolicy,
		timeout ...time.Duration,
	) ([]types.Data, error)
}

type remoteDataManagerImpl struct {
	dataManager    data.DataManager
	networkManager network.NetworkManager
	visitorManager storage.VisitorManager
}

func NewRemoteDataManager(
	dataManager data.DataManager,
	networkManager network.NetworkManager,
	visitorManager storage.VisitorManager,
) RemoteDataManager {
	remoteDataManagerImpl := &remoteDataManagerImpl{
		dataManager:    dataManager,
		networkManager: networkManager,
		visitorManager: visitorManager,
	}
	logging.Debug(
		"CALL/RETURN: NewRemoteDataManager(dataManager, networkManager, visitorManager) -> (remoteDataManagerImpl)")
	return remoteDataManagerImpl
}

func (rdm *remoteDataManagerImpl) GetData(key string, timeout ...time.Duration) ([]byte, error) {
	logging.Debug("CALL: remoteDataManagerImpl.GetData(key: %s, timeout: %s)", key, timeout)
	timeoutValue := time.Duration(-1)
	if len(timeout) > 0 {
		timeoutValue = timeout[0]
	}
	out, err := rdm.networkManager.GetRemoteData(key, timeoutValue)
	if err != nil {
		logging.Error("Failed to fetch remote data for %s: %s", key, err)
		out = nil
	}
	logging.Debug(
		"RETURN: remoteDataManagerImpl.GetData(key: %s, timeout: %s) -> (remoteData: %s, error: %s)",
		key, timeout, out, err)
	return out, err
}

func (rdm *remoteDataManagerImpl) GetVisitorData(
	visitorCode string,
	filter types.RemoteVisitorDataFilter,
	addData bool,
	fetchPolicy types.FetchPolicy,
	timeout ...time.Duration,
) ([]types.Data, error) {
	logging.Debug(
		"CALL: remoteDataManagerImpl.GetVisitorData(visitorCode: %s, filter: %s, addData: %s, fetchPolicy: %s, "+
			"timeout: %s)", visitorCode, filter, addData, fetchPolicy, timeout)
	// TODO: Uncomment with the next major update
	//if err := utils.ValidateVisitorCode(visitorCode); err != nil {
	//	return nil, err
	//}
	timeoutValue := time.Duration(-1)
	if len(timeout) > 0 {
		timeoutValue = timeout[0]
	}
	visitor := rdm.visitorManager.GetVisitor(visitorCode)
	if canSkipFetch(visitor, fetchPolicy) {
		logging.Debug("Remote visitor data of '%s' is already fetched, the request is skipped", visitorCode)
		return []types.Data{}, nil
	}
	var isUniqueIdentifier bool
	if visitor != nil {
		isUniqueIdentifier = visitor.IsUniqueIdentifier()
	}
	filter.ApplyDefaultValues()
	out, err := rdm.networkManager.GetRemoteVisitorData(visitorCode, filter, isUniqueIdentifier, timeoutValue)
	if err != nil {
		logging.Error("Failed to fetch remote visitor data for %s: %s", visitorCode, err)
		logging.Debug(
			"RETURN: remoteDataManagerImpl.GetVisitorData(visitorCode: %s, filter: %s, addData: %s, fetchPolicy: %s, "+
				"isUniqueIdentifier: %s, timeout: %s) -> (remoteVisitorData: <nil>, error: %s)",
			visitorCode, filter, addData, fetchPolicy, isUniqueIdentifier, timeout, err)
		return nil, err
	}
	data := newRemoteVisitorData(filter)
	if err = json.Unmarshal(out, &data); err != nil {
		logging.Debug(
			"RETURN: remoteDataManagerImpl.GetVisitorData(visitorCode: %s, filter: %s, addData: %s, fetchPolicy: %s, "+
				"isUniqueIdentifier: %s, timeout: %s) -> (remoteVisitorData: <nil>, error: %s)",
			visitorCode, filter, addData, fetchPolicy, isUniqueIdentifier, timeout, err)
		return nil, err
	}
	data.MarkVisitorDataAsSent(rdm.dataManager.DataFile().CustomDataInfo())
	visitor = rdm.visitorManager.GetOrCreateVisitor(visitorCode)
	if addData {
		// Cannot use `visitorManager.AddData` because it could use remote visitor data for mapping
		visitor.AddBaseData(false, data.CollectDataToAdd()...)
	}
	if (filter.VisitorCode == true) && (data.visitorCode != "") {
		// We apply visitor code from the latest visit fetched from Data API
		visitor.SetMappingIdentifier(&data.visitorCode)
	}
	visitor.UpdateRemoteDataFetchTime()
	visitorData := data.CollectVisitorDataToReturn()
	logging.Debug(
		"RETURN: remoteDataManagerImpl.GetVisitorData(visitorCode: %s, filter: %s, addData: %s, fetchPolicy: %s, "+
			"isUniqueIdentifier: %s, timeout: %s) -> (remoteVisitorData: %s, error: <nil>)",
		visitorCode, filter, addData, fetchPolicy, isUniqueIdentifier, timeout, visitorData)
	return visitorData, nil
}

// canSkipFetch returns true if the data was already fetched and the fetch policy allows skipping the request.
func canSkipFetch(visitor storage.Visitor, fetchPolicy types.FetchPolicy) bool {
	if visitor == nil {
		return false
	}
	fetchTime := visitor.RemoteDataFetchTime()
	if fetchTime == 0 {
		return false
	}
	switch fetchPolicy.Kind() {
	case types.FetchPolicyKindPerSession:
		return true
	case types.FetchPolicyKindMaxAge:
		// A negative age (the system clock was moved back) counts as not older than the max age.
		age := time.Duration(time.Now().UnixMilli()-fetchTime) * time.Millisecond
		return age < fetchPolicy.MaxAge()
	}
	return false
}
